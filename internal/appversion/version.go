package appversion

// Version is the application semantic version. It can be overridden at link time
// via -ldflags "-X SambaClient/internal/appversion.Version=...".
var Version = "1.0.0"
