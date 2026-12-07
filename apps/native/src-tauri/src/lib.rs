// On macOS, Linux and iOS the bundled app is served from `tauri://localhost`,
// which sends no Referer header, so Tiny Cloud cannot validate the TinyMCE API
// key and disables the editor. Serving the assets from a fixed loopback origin
// (`http://localhost:<port>`) gives Tiny Cloud a domain it accepts. Windows and
// Android already use `http://tauri.localhost`, which Tiny Cloud accepts.
// The port must stay fixed: localStorage (and the login session) is per origin.
#[cfg(any(target_os = "macos", target_os = "linux", target_os = "ios"))]
const LOCALHOST_PORT: u16 = 47815;

#[cfg(any(target_os = "macos", target_os = "linux", target_os = "ios"))]
mod loopback;

#[cfg_attr(mobile, tauri::mobile_entry_point)]
pub fn run() {
    // OTA: serve the newest downloaded frontend in place of the bundled one
    // (falls back to the bundled files). Updates apply silently next launch.
    let mut context = tauri::generate_context!();
    let ota = tauri_plugin_ota::wrap(&mut context);

    let builder = tauri::Builder::default()
        .plugin(tauri_plugin_ota::init(ota))
        .plugin(tauri_plugin_deep_link::init())
        .plugin(tauri_plugin_os::init())
        .plugin(tauri_plugin_shell::init())
        .plugin(tauri_plugin_oauth::init())
        .plugin(tauri_plugin_google_auth::init());

    // Only switch origins for bundled builds, and only if the app can hold the
    // port on both loopback addresses. If another process holds either, the
    // webview could load that process's page with IPC access, so fall back to
    // `tauri://` instead. See `loopback.rs`.
    #[cfg(any(target_os = "macos", target_os = "linux", target_os = "ios"))]
    let mut listeners = if cfg!(dev) {
        None
    } else {
        loopback::reserve(LOCALHOST_PORT)
    };
    #[cfg(any(target_os = "macos", target_os = "linux", target_os = "ios"))]
    let use_localhost = listeners.is_some();
    #[cfg(not(any(target_os = "macos", target_os = "linux", target_os = "ios")))]
    let use_localhost = false;

    builder
        // `tauri.conf.json` sets the main window to `create: false` so it is
        // built here, where the URL can point at the localhost server.
        .setup(move |app| {
            #[cfg(any(target_os = "macos", target_os = "linux", target_os = "ios"))]
            if let Some(listeners) = listeners.take() {
                loopback::serve(app.handle(), listeners);
            }
            create_main_window(app, use_localhost)
        })
        .run(context)
        .expect("error while running tauri application");
}

fn create_main_window(
    app: &mut tauri::App,
    use_localhost: bool,
) -> Result<(), Box<dyn std::error::Error>> {
    #[allow(unused_mut)]
    let mut config = app
        .config()
        .app
        .windows
        .iter()
        .find(|window| window.label == "main")
        .cloned()
        .ok_or("main window missing from tauri config")?;

    #[cfg(any(target_os = "macos", target_os = "linux", target_os = "ios"))]
    if use_localhost {
        config.url =
            tauri::WebviewUrl::External(format!("http://localhost:{LOCALHOST_PORT}/").parse()?);
    }
    #[cfg(not(any(target_os = "macos", target_os = "linux", target_os = "ios")))]
    let _ = use_localhost;

    tauri::WebviewWindowBuilder::from_config(app.handle(), &config)?.build()?;
    Ok(())
}
