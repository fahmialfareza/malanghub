//! Serves the bundled assets on `http://localhost:<port>` (see `lib.rs` for
//! why). Replaces `tauri-plugin-localhost`, which released its startup probe
//! and bound the port later in a background thread, and only on 127.0.0.1.
//! That left two ways for another local process to serve the IPC-privileged
//! origin instead of the app: win the probe-to-bind race, or listen on
//! `[::1]`, which `localhost` may resolve to first.
//!
//! Here the app binds `127.0.0.1` and `[::1]` itself before any window exists
//! and serves from those exact sockets for its whole lifetime, so the origin
//! is either fully owned by the app or not used at all.

use std::io::ErrorKind;
use std::net::{Ipv4Addr, Ipv6Addr, TcpListener};

use tauri::{AppHandle, Runtime};
use tiny_http::{Header, Response, Server};

/// Sockets reserved for the loopback origin.
pub struct Listeners {
    v4: TcpListener,
    v6: Option<TcpListener>,
}

/// Binds the port on both loopback addresses. Returns `None` (so the caller
/// falls back to `tauri://`) if another process holds either one. A missing
/// IPv6 stack is fine: then nobody can listen on `[::1]` either.
pub fn reserve(port: u16) -> Option<Listeners> {
    let v4 = TcpListener::bind((Ipv4Addr::LOCALHOST, port)).ok()?;
    let v6 = match TcpListener::bind((Ipv6Addr::LOCALHOST, port)) {
        Ok(listener) => Some(listener),
        Err(err) if err.kind() == ErrorKind::AddrInUse => return None,
        Err(_) => None,
    };
    Some(Listeners { v4, v6 })
}

/// Serves the app's assets on every reserved socket, each on its own thread.
pub fn serve<R: Runtime>(app: &AppHandle<R>, listeners: Listeners) {
    for listener in std::iter::once(listeners.v4).chain(listeners.v6) {
        let assets = app.asset_resolver();
        std::thread::spawn(move || {
            let server = match Server::from_listener(listener, None) {
                Ok(server) => server,
                Err(err) => {
                    eprintln!("loopback server failed to start: {err}");
                    return;
                }
            };
            for req in server.incoming_requests() {
                let path = req
                    .url()
                    .split(['?', '#'])
                    .next()
                    .unwrap_or("/")
                    .to_string();
                let response = match assets.get(path) {
                    Some(asset) => {
                        let mut resp = Response::from_data(asset.bytes);
                        let mut headers = vec![
                            ("Content-Type", asset.mime_type),
                            ("Cache-Control", "no-cache".to_string()),
                        ];
                        if let Some(csp) = asset.csp_header {
                            headers.push(("Content-Security-Policy", csp));
                        }
                        for (name, value) in headers {
                            if let Ok(header) = Header::from_bytes(name.as_bytes(), value) {
                                resp.add_header(header);
                            }
                        }
                        resp
                    }
                    None => Response::from_string("Not Found").with_status_code(404),
                };
                let _ = req.respond(response);
            }
        });
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn free_port() -> u16 {
        TcpListener::bind((Ipv4Addr::LOCALHOST, 0))
            .unwrap()
            .local_addr()
            .unwrap()
            .port()
    }

    #[test]
    fn reserves_free_port_and_blocks_others() {
        let port = free_port();
        let held = reserve(port).expect("free port should be reserved");
        // While the app holds it, nobody else can take either address.
        assert!(TcpListener::bind((Ipv4Addr::LOCALHOST, port)).is_err());
        if held.v6.is_some() {
            assert!(TcpListener::bind((Ipv6Addr::LOCALHOST, port)).is_err());
        }
        assert!(reserve(port).is_none());
    }

    #[test]
    fn falls_back_when_ipv6_loopback_is_taken() {
        let Ok(squatter) = TcpListener::bind((Ipv6Addr::LOCALHOST, 0)) else {
            return; // no IPv6 on this machine
        };
        let port = squatter.local_addr().unwrap().port();
        if TcpListener::bind((Ipv4Addr::LOCALHOST, port)).is_err() {
            return; // port busy on IPv4 too; nothing to check
        }
        assert!(reserve(port).is_none());
    }

    #[test]
    fn falls_back_when_ipv4_loopback_is_taken() {
        let squatter = TcpListener::bind((Ipv4Addr::LOCALHOST, 0)).unwrap();
        let port = squatter.local_addr().unwrap().port();
        assert!(reserve(port).is_none());
    }
}
