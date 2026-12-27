package gui

import (
	"log"
	"os"
	"runtime/pprof"
	"time"

	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/popup"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

type IntegrationTest interface {
	Run(*GuiDriver)
}

func (gui *Gui) handleTestMode() {
	test := gui.integrationTest
	// Fork: the empty workspace starts the test too, and the first repository opened from it lays
	// the views out for the first time again.
	if gui.testModeStarted {
		return
	}
	gui.testModeStarted = true
	if os.Getenv(components.SANDBOX_ENV_VAR) == "true" {
		return
	}

	if test != nil {
		waitUntilIdle := func() {
			gui.c.GocuiGui().WaitUntilIdle()
		}

		go utils.Safe(func() {
			waitUntilIdle()

			toastChan := make(chan string, 100)
			gui.PopupHandler.(*popup.PopupHandler).SetToastFunc(
				func(message string, kind types.ToastKind) { toastChan <- message })

			test.Run(&GuiDriver{gui: gui, toastChan: toastChan, headless: Headless()})

			gui.g.Update(func(*gocui.Gui) error {
				return gocui.ErrQuit
			})

			// Wait for the event loop to actually exit.
			<-gui.g.LoopExited()
		})

		if os.Getenv(components.WAIT_FOR_DEBUGGER_ENV_VAR) == "" {
			// Fork: 120 seconds instead of upstream's 40. Slow scenarios take over 40
			// seconds when other work is using the machine, and this is only here to
			// catch hangs.
			timeout := 120 * time.Second * testTimeoutMultiplier
			go utils.Safe(func() {
				time.Sleep(timeout)
				// Dump all goroutine stacks before dying, so a hung test shows
				// where it got stuck rather than just that it timed out. The
				// test harness surfaces this process's stderr on failure.
				_ = pprof.Lookup("goroutine").WriteTo(os.Stderr, 2)
				log.Fatalf("%v is up, lazygit integration test took too long to complete", timeout)
			})
		}
	}
}

func Headless() bool {
	return os.Getenv("LAZYGIT_HEADLESS") != ""
}
