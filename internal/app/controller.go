package app

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	_ "github.com/gogpu/gg/gpu"
	"github.com/gogpu/gogpu"
	"github.com/gogpu/systray"
	uiapp "github.com/gogpu/ui/app"
	"github.com/gogpu/ui/core/button"
	"github.com/gogpu/ui/core/checkbox"
	"github.com/gogpu/ui/core/dialog"
	"github.com/gogpu/ui/core/scrollview"
	"github.com/gogpu/ui/desktop"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/theme/fluent"
	"github.com/gogpu/ui/widget"

	"keep-wake-up/internal/config"
	"keep-wake-up/internal/mouse"
)

const windowTitle = "Keep Wake Up"

type Controller struct {
	ctx      context.Context
	cancel   context.CancelFunc
	state    *State
	service  *mouse.Service
	theme    *fluent.Theme
	gogpuApp *gogpu.App
	uiApp    *uiapp.App
	tray     *systray.SystemTray

	cfgMu    sync.Mutex
	quitOnce sync.Once
}

func Run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	ctx, cancel := context.WithCancel(context.Background())

	service := mouse.NewService(mouse.Settings{
		Enabled:         cfg.Enabled,
		IntervalMinutes: cfg.IntervalMinutes,
		PixelOffset:     cfg.PixelOffset,
	})

	go func() {
		if err := service.Run(ctx); err != nil && err != context.Canceled {
			log.Printf("mouse service stopped: %v", err)
		}
	}()

	controller := &Controller{
		ctx:     ctx,
		cancel:  cancel,
		state:   NewState(cfg, service),
		service: service,
		theme:   fluent.NewTheme(fluent.WithAccentColor(widget.Hex(0x0E7490))),
	}

	return controller.run()
}

func (c *Controller) run() error {
	c.gogpuApp = gogpu.NewApp(gogpu.DefaultConfig().
		WithTitle(windowTitle).
		WithSize(1000, 800).
		WithContinuousRender(true).
		WithRenderMode(gogpu.RenderModeCPU))

	c.uiApp = uiapp.New(
		uiapp.WithWindowProvider(c.gogpuApp),
		uiapp.WithPlatformProvider(c.gogpuApp),
		uiapp.WithEventSource(c.gogpuApp.EventSource()),
		uiapp.WithTheme(c.theme.AsTheme()),
	)
	c.uiApp.SetRoot(c.buildRoot())

	c.setupTray()
	c.gogpuApp.OnClose(func() {
		c.hideWindow()
	})

	go func() {
		time.Sleep(100 * time.Millisecond)
		c.hideWindow()
	}()

	return desktop.Run(c.gogpuApp, c.uiApp)
}

func (c *Controller) setupTray() {
	c.buildTray()
	c.state.SetOnChange(func(cfg config.Config) {
		c.buildTray()
		c.invalidateUI()
	})
}

func (c *Controller) buildTray() {
	if c.tray != nil {
		c.tray.Remove()
	}

	tray := systray.New()
	menu := systray.NewMenu()

	menu.Add("Move Mouse Now", func() {
		cfg := c.state.Snapshot()
		if err := mouse.Nudge(cfg.PixelOffset); err != nil {
			tray.ShowNotification(windowTitle, "Failed to move mouse: "+err.Error())
		}
	})

	cfg := c.state.Snapshot()
	menu.AddCheckbox("Enabled", cfg.Enabled, func() {
		current := c.state.Snapshot()
		next := current
		next.Enabled = !current.Enabled
		if err := c.state.Apply(next); err != nil {
			tray.ShowNotification(windowTitle, "Update failed: "+err.Error())
			return
		}
		c.invalidateUI()
	})

	menu.Add("Minimize Window", func() {
		c.hideWindow()
	})
	menu.AddSeparator()
	menu.Add("Quit", func() {
		c.quit()
	})

	tray.SetIcon(trayIconPNG).
		SetTooltip(c.trayTooltip(cfg)).
		SetMenu(menu).
		Show()
	tray.OnClick(func() {
		c.toggleWindow()
	})

	c.tray = tray
}

func (c *Controller) trayTooltip(cfg config.Config) string {
	status := "Paused"
	if cfg.Enabled {
		status = "Running"
	}
	return fmt.Sprintf("%s | Every %d min | Offset %d px", status, cfg.IntervalMinutes, cfg.PixelOffset)
}

func (c *Controller) buildRoot() widget.Widget {
	colors := c.theme.Colors

	content := primitives.Box(
		primitives.Box(
			primitives.Text("Keep Wake Up").FontSize(28).Bold().Color(colors.OnSurface),
			primitives.Text("Anti-sleep tool with system tray. Moves mouse slightly at set intervals and returns to original position.").
				FontSize(13).
				Color(colors.OnSurfaceSecond),
		).Gap(6),
		c.buildStatusCard(),
		c.buildStepperCard(
			"Time Interval",
			"How many minutes between each nudge",
			func() string {
				return fmt.Sprintf("%d min", c.state.Snapshot().IntervalMinutes)
			},
			func(delta int) {
				c.updateConfig(func(cfg *config.Config) {
					cfg.IntervalMinutes += delta
				})
			},
			func() {
				c.updateConfig(func(cfg *config.Config) {
					cfg.IntervalMinutes = config.Default().IntervalMinutes
				})
			},
		),
		c.buildStepperCard(
			"Pixel Offset",
			"Mouse offsets then returns to original position",
			func() string {
				return fmt.Sprintf("%d px", c.state.Snapshot().PixelOffset)
			},
			func(delta int) {
				c.updateConfig(func(cfg *config.Config) {
					cfg.PixelOffset += delta
				})
			},
			func() {
				c.updateConfig(func(cfg *config.Config) {
					cfg.PixelOffset = config.Default().PixelOffset
				})
			},
		),
		primitives.HBox(
			button.New(
				button.Text("Minimize to Tray"),
				button.OnClick(func() { c.hideWindow() }),
				button.Background(colors.FillSecond),
			),
			button.New(
				button.Text("Quit"),
				button.OnClick(c.confirmQuit),
				button.Background(colors.Error),
			),
		).Gap(10),
	).
		Padding(20).
		Gap(14).
		Background(colors.Surface)

	return scrollview.New(content,
		scrollview.DirectionOpt(scrollview.Vertical),
		scrollview.ScrollbarOpt(scrollview.ScrollbarAuto),
	)
}

func (c *Controller) buildStatusCard() widget.Widget {
	colors := c.theme.Colors
	return primitives.Box(
		primitives.Box(
			primitives.Text("Current Status").FontSize(14).Color(colors.OnSurfaceSecond),
			primitives.TextFn(func() string {
				if c.state.Snapshot().Enabled {
					return "Running"
				}
				return "Paused"
			}).FontSize(24).Bold().Color(colors.OnSurface),
		).Gap(4),
		checkbox.New(
			checkbox.LabelFn(func() string {
				if c.state.Snapshot().Enabled {
					return "Enable Auto Nudge"
				}
				return "Pause Auto Nudge"
			}),
			checkbox.CheckedFn(func() bool {
				return c.state.Snapshot().Enabled
			}),
			checkbox.OnToggle(func(checked bool) {
				c.updateConfig(func(cfg *config.Config) {
					cfg.Enabled = checked
				})
			}),
		),
	).
		Gap(12).
		Padding(16).
		Background(colors.SurfaceSecondary).
		Rounded(12).
		BorderStyle(1, colors.StrokeDefault)
}

func (c *Controller) buildStepperCard(
	title string,
	description string,
	valueFn func() string,
	change func(delta int),
	reset func(),
) widget.Widget {
	colors := c.theme.Colors

	return primitives.Box(
		primitives.Text(title).FontSize(18).Bold().Color(colors.OnSurface),
		primitives.Text(description).FontSize(13).Color(colors.OnSurfaceSecond),
		primitives.HBox(
			button.New(
				button.Text("−"),
				button.OnClick(func() { change(-1) }),
				button.Background(colors.FillSecond),
			),
			primitives.Box(
				primitives.TextFn(valueFn).FontSize(18).Bold().Color(colors.OnSurface),
			).PaddingTop(8),
			button.New(
				button.Text("+"),
				button.OnClick(func() { change(1) }),
				button.Background(colors.Accent),
			),
			button.New(
				button.Text("Reset Default"),
				button.OnClick(reset),
				button.Background(colors.AccentLight),
			),
		).Gap(10),
	).
		Gap(10).
		Padding(16).
		Background(colors.SurfaceSecondary).
		Rounded(12).
		BorderStyle(1, colors.StrokeDefault)
}

func (c *Controller) updateConfig(mutator func(*config.Config)) {
	c.cfgMu.Lock()
	defer c.cfgMu.Unlock()

	cfg := c.state.Snapshot()
	mutator(&cfg)
	cfg = cfg.Normalize()

	if err := c.state.Apply(cfg); err != nil {
		log.Printf("save config failed: %v", err)
		if c.tray != nil {
			c.tray.ShowNotification(windowTitle, "Failed to save config: "+err.Error())
		}
	}
}

func (c *Controller) invalidateUI() {
	if c.uiApp == nil {
		return
	}
	c.uiApp.Window().Context().Invalidate()
}

func (c *Controller) showWindow() {
	showWindow(windowTitle)
}

func (c *Controller) hideWindow() {
	hideWindow(windowTitle)
}

func (c *Controller) toggleWindow() {
	if isWindowVisible(windowTitle) {
		hideWindow(windowTitle)
	} else {
		showWindow(windowTitle)
	}
}

func (c *Controller) confirmQuit() {
	d := dialog.Confirm(
		"Quit",
		"Are you sure you want to exit?",
		nil,
		func() {
			c.quit()
		},
	)
	d.Show(c.uiApp.Window().Context())
}

func (c *Controller) quit() {
	c.quitOnce.Do(func() {
		c.cancel()
		if c.tray != nil {
			c.tray.Remove()
		}
		if c.gogpuApp != nil {
			c.gogpuApp.Close()
		}
	})
}
