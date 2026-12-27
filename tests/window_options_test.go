package tests

import (
	"context"
	"testing"
	"testing/fstest"

	"SambaClient/internal/appcore"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

func TestBuildAppOptionsConfiguresWindowsWindowAndOpaqueBackground(t *testing.T) {
	assets := fstest.MapFS{}
	dummy := struct{}{}

	opts := appcore.BuildAppOptions(
		assets,
		func(context.Context) {},
		func(context.Context) {},
		dummy,
	)

	if opts.Title != "Samba Control" {
		t.Fatalf("Title = %q, want %q", opts.Title, "Samba Control")
	}
	if opts.Width != 1360 || opts.Height != 940 {
		t.Fatalf("size = %dx%d, want 1360x940", opts.Width, opts.Height)
	}
	if opts.MinWidth != 1360 || opts.MinHeight != 940 {
		t.Fatalf("minSize = %dx%d, want 1360x940", opts.MinWidth, opts.MinHeight)
	}
	if opts.Frameless {
		t.Fatal("Frameless = true, want false")
	}
	if opts.AssetServer == nil || opts.AssetServer.Assets == nil {
		t.Fatal("AssetServer or Assets is nil")
	}

	wantBG := options.RGBA{R: 244, G: 245, B: 247, A: 255}
	if opts.BackgroundColour == nil || *opts.BackgroundColour != wantBG {
		t.Fatalf("BackgroundColour = %#v, want %#v", opts.BackgroundColour, wantBG)
	}

	if opts.Windows == nil {
		t.Fatal("Windows options must not be nil so WS_EX_APPWINDOW is applied")
	}
	if opts.Windows.ContentProtection {
		t.Fatal("Windows.ContentProtection = true, want false")
	}
	if opts.Windows.WindowIsTranslucent {
		t.Fatal("Windows.WindowIsTranslucent = true, want false")
	}
	if opts.Windows.WebviewIsTransparent {
		t.Fatal("Windows.WebviewIsTransparent = true, want false")
	}
	if opts.Windows.DisableWindowIcon {
		t.Fatal("Windows.DisableWindowIcon = true, want false")
	}
	if opts.Windows.Theme != windows.SystemDefault {
		t.Fatalf("Windows.Theme = %v, want %v", opts.Windows.Theme, windows.SystemDefault)
	}
	if len(opts.Bind) != 1 {
		t.Fatalf("len(Bind) = %d, want 1", len(opts.Bind))
	}
}
