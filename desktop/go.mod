module weeco/desktop

go 1.27.3

tool github.com/egoist/mygo/cmd/mygo

require (
	github.com/ProtonMail/go-crypto v1.4.1 // indirect
	github.com/cloudflare/circl v1.6.2 // indirect
	github.com/ebitengine/purego v0.11.1 // indirect
	github.com/go-text/typesetting v0.3.5 // indirect
	github.com/klauspost/compress v1.18.6 // indirect
	github.com/ulikunitz/xz v0.5.15 // indirect
	go.digitalxero.dev/rpm v0.3.4 // indirect
	golang.org/x/crypto v0.57.0 // indirect
	golang.org/x/image v0.46.0 // indirect
	golang.org/x/net v0.59.0 // indirect
	golang.org/x/sys v0.48.0 // indirect
	golang.org/x/text v0.43.0 // indirect
)

require (
	// Beta.9 rewrites the wheel glide: a notch that lands while a frame
	// waits no longer eases backwards, and notches continue from the eased
	// position instead of restarting each frame. Keep at or above it; the
	// earlier beta.6 shake showed up when scrolling fast on Windows.
	github.com/egoist/mygo v1.0.0-beta.9
	weeco v0.0.0
)

replace weeco => ..
