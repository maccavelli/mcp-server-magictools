// Package ipc is the local listener and dialer shared by HFSC and CSSA.
//
// Linux and macOS use a Unix socket. Windows uses a go-winio named pipe with
// a current-user DACL and a per-start random name. Frame ceilings, admission
// and handshake timers are fields of one listener. Nothing here is a package
// global (0044-MADR section 7).
package ipc
