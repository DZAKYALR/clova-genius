package orchestrator

import (
	"os"
	"strings"
	"testing"
)

// The USB capture phase waits up to 120 s for a device the operator may never
// plug in. The GUI must therefore hand Run a context it can cancel, and must
// actually expose a way to cancel it. The gui package is Windows-only, so the
// property is asserted against its source rather than by calling it.
func TestGUIRunsJobsWithACancellableContext(t *testing.T) {
	src, err := os.ReadFile("../gui/app_windows.go")
	if err != nil {
		t.Fatalf("read gui source: %v", err)
	}
	s := string(src)

	if strings.Contains(s, "orchestrator.Run(context.Background()") {
		t.Error("the GUI must not run jobs with a context it cannot cancel")
	}
	if !strings.Contains(s, "context.WithCancel") {
		t.Error("the GUI must derive a cancellable context for the running job")
	}
	if !strings.Contains(s, "orchestrator.Run(ctx") {
		t.Error("the GUI must pass the cancellable context into orchestrator.Run")
	}
	if !strings.Contains(s, "ui.ctxCancel") || !strings.Contains(s, "case idBtnCancel:") {
		t.Error("the GUI must store the cancel func and wire a BATAL button to it")
	}
}
