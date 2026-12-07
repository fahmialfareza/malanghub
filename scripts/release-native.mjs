import { spawn, spawnSync } from "node:child_process";
import { existsSync, mkdtempSync, openSync, readFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";

// Usage: pnpm release <ios|macos|android|windows|linux> <build-number>
//
// ios and macos run on this Mac (the self-hosted runner labeled release-mac)
// by default: the script starts the runner if it isn't running, follows the
// run until it ends and stops the runner again. MALANGHUB_MACOS_RUNNER=github
// runs them on a GitHub-hosted Mac instead. See apps/native/RELEASE.md.
const [platform, buildNumber] = process.argv.slice(2);
const ref = process.env.MALANGHUB_RELEASE_REF || getCurrentBranch();
const macosRunner = process.env.MALANGHUB_MACOS_RUNNER || "self-hosted";
const runnerDir =
  process.env.MALANGHUB_RUNNER_DIR ||
  "/Volumes/Reza PM9A1/actions-runner/malanghub";
// The runner this script started, stopped again at the end.
let runner = null;

if (!/^[1-9]\d*$/.test(buildNumber ?? "")) {
  fail(
    "Build number must be a positive integer, for example: pnpm release android 100",
  );
}

if (!["self-hosted", "github"].includes(macosRunner)) {
  fail("MALANGHUB_MACOS_RUNNER must be self-hosted or github");
}

const build = parseInt(buildNumber, 10);
const releaseVersion = `${Math.floor(build / 100)}.${Math.floor((build % 100) / 10)}.${build % 10}`;

const workflows = {
  android: {
    file: "native-android-play-store.yml",
    inputs: {
      build_number: buildNumber,
      track: process.env.MALANGHUB_ANDROID_TRACK || "production",
      status: process.env.MALANGHUB_ANDROID_STATUS || "draft",
    },
  },
  ios: {
    file: "native-ios-app-store.yml",
    mac: true,
    inputs: {
      build_number: buildNumber,
      export_method:
        process.env.MALANGHUB_IOS_EXPORT_METHOD || "app-store-connect",
      macos_runner: macosRunner,
    },
  },
  linux: {
    file: "native-linux-snapcraft.yml",
    inputs: {
      build_number: buildNumber,
      channel: process.env.MALANGHUB_SNAP_CHANNEL || "stable",
    },
  },
  macos: {
    file: "native-macos-app-store.yml",
    mac: true,
    inputs: {
      build_number: buildNumber,
      macos_runner: macosRunner,
    },
  },
  windows: {
    file: "native-windows-msix.yml",
    inputs: {
      build_number: buildNumber,
    },
  },
};

if (!platform || !workflows[platform]) {
  fail(
    `Usage: pnpm release <${Object.keys(workflows).join("|")}> <build-number>`,
  );
}

const workflow = workflows[platform];
const local = Boolean(workflow.mac) && macosRunner === "self-hosted";

if (local && !existsSync(join(runnerDir, "run.sh"))) {
  fail(
    [
      `No self-hosted runner in ${runnerDir}.`,
      "Set it up (apps/native/RELEASE.md), set MALANGHUB_RUNNER_DIR to its folder,",
      "or run on a GitHub-hosted Mac with MALANGHUB_MACOS_RUNNER=github.",
    ].join("\n"),
  );
}

run("gh", ["auth", "status"], {
  errorMessage: "GitHub CLI is not authenticated. Run `gh auth login` first.",
});

// Start the runner unless it already runs on this Mac. GitHub keeps showing a
// stopped runner as online for a few minutes, so check the process.
if (local && !isLocalRunnerRunning()) {
  runner = await startRunner();
}

const args = ["workflow", "run", workflow.file, "--ref", ref];

for (const [key, value] of Object.entries(workflow.inputs)) {
  args.push("-f", `${key}=${value}`);
}

const dispatchedAt = Date.now();
run("gh", args);

console.log(
  [
    `Dispatched ${workflow.file}`,
    `platform: ${platform}`,
    `version: ${releaseVersion}`,
    `build: ${buildNumber}`,
    `ref: ${ref}`,
    ...(workflow.mac
      ? [
          `mac: ${local ? "this Mac (self-hosted runner)" : "GitHub-hosted Mac"}`,
        ]
      : []),
  ].join("\n"),
);

if (!local) {
  console.log(
    `\nWatch it with: gh run list --workflow ${workflow.file} --limit 5`,
  );
  process.exit(0);
}

// The runner has to stay up until the run ends, so follow it here.
const runId = await findRunId(dispatchedAt);
if (!runId) {
  stopRunner();
  fail(
    `Couldn't find the run. Check gh run list --workflow ${workflow.file}; start the runner from ${runnerDir} with ./run.sh if it still waits.`,
  );
}

// Ctrl+C cancels the run and waits for it to end, so the job's cleanup step
// (keychain list, provisioning profiles, App Store Connect key) still runs on
// this Mac before the runner stops. A second Ctrl+C stops the runner at once.
let interrupted = false;
for (const signal of ["SIGINT", "SIGTERM"]) {
  process.removeAllListeners(signal);
  process.on(signal, () => {
    if (interrupted) {
      stopRunner();
      console.error(
        "Stopped before the job's cleanup finished. Check `security list-keychains -d user` and ~/Library/Developer/Xcode/UserData/Provisioning Profiles.",
      );
      process.exit(130);
    }
    interrupted = true;
    console.log(
      `\nCancelling run ${runId} and waiting for its cleanup on this Mac (Ctrl+C again stops the runner now).`,
    );
    spawnSync("gh", ["run", "cancel", runId], { stdio: "inherit" });
  });
}

console.log(
  `\nFollowing run ${runId} (Ctrl+C cancels it and stops the runner).\n`,
);
// gh run watch also exits on a network error or an API hiccup. Stopping the
// runner then kills the job mid-build, so keep following until GitHub
// reports the run as completed.
while (true) {
  if (!interrupted) {
    await runAsync("gh", ["run", "watch", runId, "--exit-status"]);
  }
  const status = ghRunField(runId, "status");
  if (status === "completed") break;
  if (!interrupted)
    console.log(`Run ${runId} is still going; following it again.`);
  await sleep(interrupted ? 5000 : 15000);
}
const conclusion = ghRunField(runId, "conclusion");
stopRunner();
process.exit(interrupted ? 130 : conclusion === "success" ? 0 : 1);

function isLocalRunnerRunning() {
  const result = spawnSync("pgrep", ["-f", `${runnerDir}/bin/Runner.Listener`]);
  return result.status === 0;
}

// Runs the runner from this Terminal, not as a launchd service: it lives on
// the external SSD, and macOS doesn't let background services read it.
async function startRunner() {
  const logDir = mkdtempSync(join(tmpdir(), "malanghub-runner-"));
  const logPath = join(logDir, "runner.log");
  const log = openSync(logPath, "a");
  const child = spawn("bash", ["./run.sh"], {
    cwd: runnerDir,
    detached: true,
    stdio: ["ignore", log, log],
  });
  runner = child;
  console.log(`Started the Mac runner (log: ${logPath}).`);

  // Stop it with the release, also on Ctrl+C before the run is dispatched.
  for (const signal of ["SIGINT", "SIGTERM"]) {
    process.on(signal, () => {
      stopRunner();
      process.exit(130);
    });
  }

  // Wait until it listens for jobs, so the job gets picked up.
  for (let i = 0; i < 40; i++) {
    await sleep(1500);
    const text = readFileSync(logPath, "utf8");
    if (text.includes("Listening for Jobs")) return child;
    if (child.exitCode !== null) break;
  }
  stopRunner();
  fail(
    `The Mac runner didn't start. See ${logPath} and apps/native/RELEASE.md.`,
  );
}

function stopRunner() {
  if (!runner) return;
  try {
    // The runner stops cleanly on SIGINT, like Ctrl+C in ./run.sh; signal its
    // whole process group (run.sh and Runner.Listener).
    process.kill(-runner.pid, "SIGINT");
  } catch {}
  runner = null;
  // Wait until it has really exited: a release started right after this one
  // must not see a runner that is still shutting down and skip starting its own
  // (the iOS job then stays queued with no runner).
  for (let i = 0; i < 120 && isLocalRunnerRunning(); i++) spawnSync("sleep", ["0.5"]);
  console.log("Stopped the Mac runner.");
}

// The run started by this dispatch: the newest workflow_dispatch run of the
// workflow created after it. gh workflow run doesn't print the run ID.
async function findRunId(since) {
  for (let i = 0; i < 20; i++) {
    await sleep(3000);
    const result = spawnSync(
      "gh",
      [
        "run",
        "list",
        "--workflow",
        workflow.file,
        "--event",
        "workflow_dispatch",
        "--limit",
        "5",
        "--json",
        "databaseId,createdAt",
      ],
      { encoding: "utf8" },
    );
    if (result.status !== 0) continue;
    const runs = JSON.parse(result.stdout || "[]").filter(
      (item) => Date.parse(item.createdAt) >= since - 10_000,
    );
    if (runs.length) return String(runs[0].databaseId);
  }
  return null;
}

function ghRunField(id, field) {
  const result = spawnSync(
    "gh",
    ["run", "view", id, "--json", field, "--jq", `.${field}`],
    {
      encoding: "utf8",
    },
  );
  return result.status === 0 ? result.stdout.trim() : "";
}

function runAsync(command, args) {
  return new Promise((resolve) => {
    const child = spawn(command, args, { stdio: "inherit" });
    child.on("close", (code) => resolve(code));
    child.on("error", () => resolve(1));
  });
}

function sleep(ms) {
  return new Promise((resolve) => setTimeout(resolve, ms));
}

function getCurrentBranch() {
  const result = spawnSync("git", ["branch", "--show-current"], {
    encoding: "utf8",
  });
  return result.stdout.trim() || "main";
}

function run(command, args, options = {}) {
  const result = spawnSync(command, args, {
    stdio: "inherit",
    shell: false,
  });

  if (result.status !== 0) {
    stopRunner();
    fail(
      options.errorMessage || `Command failed: ${command} ${args.join(" ")}`,
    );
  }
}

function fail(message) {
  console.error(message);
  process.exit(1);
}
