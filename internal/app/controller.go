package app

import (
	"context"
	"fmt"
	"image/color"
	"log"
	"runtime"
	"sync"

	"gioui.org/app"
	"gioui.org/io/system"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"github.com/gogpu/systray"

	"keep-wake-up/internal/config"
	"keep-wake-up/internal/mouse"
)

const windowTitle = "Keep Wake Up"

type Controller struct {
	ctx     context.Context
	cancel  context.CancelFunc
	state   *State
	service *mouse.Service
	theme   *material.Theme
	window  *app.Window
	tray    *systray.SystemTray

	quitOnce sync.Once

	// UI state
	enabledCheck   widget.Bool
	intervalMinus  widget.Clickable
	intervalPlus   widget.Clickable
	intervalReset  widget.Clickable
	pixelMinus     widget.Clickable
	pixelPlus      widget.Clickable
	pixelReset     widget.Clickable
	minimizeBtn    widget.Clickable
	quitBtn        widget.Clickable
	quitConfirmBtn widget.Clickable
	quitCancelBtn  widget.Clickable
	showQuitDialog bool
	scrollList     widget.List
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
		theme:   material.NewTheme(),
	}

	// Run gio in a separate OS thread
	go func() {
		runtime.LockOSThread()
		controller.run()
	}()

	// Setup and run systray on main thread (blocking)
	controller.setupTray()

	return nil
}

func (c *Controller) run() {
	c.window = new(app.Window)
	c.window.Option(
		app.Title(windowTitle),
		app.Size(unit.Dp(600), unit.Dp(800)),
	)
	c.scrollList.Axis = layout.Vertical

	var ops op.Ops
	for {
		e := c.window.Event()
		switch e := e.(type) {
		case app.DestroyEvent:
			c.quit()
			return
		case app.FrameEvent:
			ops.Reset()
			gtx := app.NewContext(&ops, e)
			c.layoutUI(gtx)
			e.Frame(gtx.Ops)
		}
	}
}

func (c *Controller) setupTray() {
	c.buildTray()
	c.state.SetOnChange(func(cfg config.Config) {
		if c.tray != nil {
			c.tray.SetTooltip(c.trayTooltip(cfg))
		}
		c.window.Invalidate()
	})

	// Run systray event loop on main thread (blocking)
	if err := c.tray.Run(); err != nil {
		log.Printf("Systray run error: %v", err)
	}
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
		c.buildTray()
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

func (c *Controller) layoutUI(gtx layout.Context) layout.Dimensions {
	// Handle button clicks
	if c.minimizeBtn.Clicked(gtx) {
		c.hideWindow()
	}
	if c.quitBtn.Clicked(gtx) {
		c.showQuitDialog = true
	}
	if c.quitConfirmBtn.Clicked(gtx) {
		c.quit()
	}
	if c.quitCancelBtn.Clicked(gtx) {
		c.showQuitDialog = false
	}
	if c.intervalMinus.Clicked(gtx) {
		c.updateConfig(func(cfg *config.Config) {
			cfg.IntervalMinutes -= 1
		})
	}
	if c.intervalPlus.Clicked(gtx) {
		c.updateConfig(func(cfg *config.Config) {
			cfg.IntervalMinutes += 1
		})
	}
	if c.intervalReset.Clicked(gtx) {
		c.updateConfig(func(cfg *config.Config) {
			cfg.IntervalMinutes = config.Default().IntervalMinutes
		})
	}
	if c.pixelMinus.Clicked(gtx) {
		c.updateConfig(func(cfg *config.Config) {
			cfg.PixelOffset -= 1
		})
	}
	if c.pixelPlus.Clicked(gtx) {
		c.updateConfig(func(cfg *config.Config) {
			cfg.PixelOffset += 1
		})
	}
	if c.pixelReset.Clicked(gtx) {
		c.updateConfig(func(cfg *config.Config) {
			cfg.PixelOffset = config.Default().PixelOffset
		})
	}

	// Handle checkbox changes
	if c.enabledCheck.Update(gtx) {
		c.updateConfig(func(cfg *config.Config) {
			cfg.Enabled = c.enabledCheck.Value
			c.buildTray()
		})
	}

	cfg := c.state.Snapshot()

	// Main layout
	mainLayout := layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: unit.Dp(12), Bottom: unit.Dp(6), Left: unit.Dp(16), Right: unit.Dp(16)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						title := material.H5(c.theme, "Keep Wake Up")
						title.Color = color.NRGBA{R: 0, G: 0, B: 0, A: 255}
						return title.Layout(gtx)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						subtitle := material.Body2(c.theme, "Anti-sleep tool with system tray. Moves mouse slightly at set intervals and returns to original position.")
						subtitle.Color = color.NRGBA{R: 100, G: 100, B: 100, A: 255}
						return subtitle.Layout(gtx)
					}),
				)
			})
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return c.layoutStatusCard(gtx)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return c.layoutStepperCard(gtx, "Time Interval", "How many minutes between each nudge",
				fmt.Sprintf("%d min", cfg.IntervalMinutes),
				&c.intervalMinus, &c.intervalPlus, &c.intervalReset)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return c.layoutStepperCard(gtx, "Pixel Offset", "Mouse offsets then returns to original position",
				fmt.Sprintf("%d px", cfg.PixelOffset),
				&c.pixelMinus, &c.pixelPlus, &c.pixelReset)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: unit.Dp(8), Left: unit.Dp(16), Right: unit.Dp(16)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Spacing: layout.SpaceEnd}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						btn := material.Button(c.theme, &c.minimizeBtn, "Minimize to Tray")
						btn.Background = color.NRGBA{R: 200, G: 200, B: 200, A: 255}
						return btn.Layout(gtx)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return layout.Inset{Left: unit.Dp(8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							btn := material.Button(c.theme, &c.quitBtn, "Quit")
							btn.Background = color.NRGBA{R: 220, G: 53, B: 69, A: 255}
							return btn.Layout(gtx)
						})
					}),
				)
			})
		}),
	)

	// Show quit dialog if needed
	if c.showQuitDialog {
		return layout.Stack{}.Layout(gtx,
			layout.Expanded(func(gtx layout.Context) layout.Dimensions {
				return mainLayout
			}),
			layout.Expanded(func(gtx layout.Context) layout.Dimensions {
				// Semi-transparent overlay
				overlayColor := color.NRGBA{R: 0, G: 0, B: 0, A: 128}
				defer clip.Rect{Max: gtx.Constraints.Max}.Push(gtx.Ops).Pop()
				paint.ColorOp{Color: overlayColor}.Add(gtx.Ops)
				paint.PaintOp{}.Add(gtx.Ops)
				// Dialog box
				return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.UniformInset(unit.Dp(16)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return widget.Border{
							Color: color.NRGBA{R: 255, G: 255, B: 255, A: 255},
							Width: unit.Dp(2),
						}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return layout.UniformInset(unit.Dp(16)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
									layout.Rigid(func(gtx layout.Context) layout.Dimensions {
										title := material.H6(c.theme, "Quit")
										title.Color = color.NRGBA{R: 0, G: 0, B: 0, A: 255}
										return title.Layout(gtx)
									}),
									layout.Rigid(func(gtx layout.Context) layout.Dimensions {
										return layout.Inset{Top: unit.Dp(8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
											label := material.Body1(c.theme, "Are you sure you want to exit?")
											label.Color = color.NRGBA{R: 0, G: 0, B: 0, A: 255}
											return label.Layout(gtx)
										})
									}),
									layout.Rigid(func(gtx layout.Context) layout.Dimensions {
										return layout.Inset{Top: unit.Dp(12)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
											return layout.Flex{Axis: layout.Horizontal, Spacing: layout.SpaceEnd}.Layout(gtx,
												layout.Rigid(func(gtx layout.Context) layout.Dimensions {
													btn := material.Button(c.theme, &c.quitCancelBtn, "Cancel")
													btn.Background = color.NRGBA{R: 200, G: 200, B: 200, A: 255}
													return btn.Layout(gtx)
												}),
												layout.Rigid(func(gtx layout.Context) layout.Dimensions {
													return layout.Inset{Left: unit.Dp(8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
														btn := material.Button(c.theme, &c.quitConfirmBtn, "Quit")
														btn.Background = color.NRGBA{R: 220, G: 53, B: 69, A: 255}
														return btn.Layout(gtx)
													})
												}),
											)
										})
									}),
								)
							})
						})
					})
				})
			}),
		)
	}

	return mainLayout
}

func (c *Controller) layoutStatusCard(gtx layout.Context) layout.Dimensions {
	cfg := c.state.Snapshot()
	return layout.Inset{Top: unit.Dp(6), Left: unit.Dp(16), Right: unit.Dp(16)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return widget.Border{
			Color: color.NRGBA{R: 200, G: 200, B: 200, A: 255},
			Width: unit.Dp(1),
		}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.UniformInset(unit.Dp(12)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								label := material.Body2(c.theme, "Current Status")
								label.Color = color.NRGBA{R: 100, G: 100, B: 100, A: 255}
								return label.Layout(gtx)
							}),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								status := "Paused"
								if cfg.Enabled {
									status = "Running"
								}
								label := material.H6(c.theme, status)
								label.Color = color.NRGBA{R: 0, G: 0, B: 0, A: 255}
								return label.Layout(gtx)
							}),
						)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return layout.Inset{Top: unit.Dp(8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							checkLabel := "Pause Auto Nudge"
							if cfg.Enabled {
								checkLabel = "Enable Auto Nudge"
							}
							return material.CheckBox(c.theme, &c.enabledCheck, checkLabel).Layout(gtx)
						})
					}),
				)
			})
		})
	})
}

func (c *Controller) layoutStepperCard(gtx layout.Context, title, description, value string, minus, plus, reset *widget.Clickable) layout.Dimensions {
	return layout.Inset{Top: unit.Dp(6), Left: unit.Dp(16), Right: unit.Dp(16)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return widget.Border{
			Color: color.NRGBA{R: 200, G: 200, B: 200, A: 255},
			Width: unit.Dp(1),
		}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.UniformInset(unit.Dp(12)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						label := material.H6(c.theme, title)
						label.Color = color.NRGBA{R: 0, G: 0, B: 0, A: 255}
						return label.Layout(gtx)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return layout.Inset{Top: unit.Dp(2)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							label := material.Body2(c.theme, description)
							label.Color = color.NRGBA{R: 100, G: 100, B: 100, A: 255}
							return label.Layout(gtx)
						})
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return layout.Inset{Top: unit.Dp(8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									btn := material.Button(c.theme, minus, "-")
									btn.Background = color.NRGBA{R: 200, G: 200, B: 200, A: 255}
									return btn.Layout(gtx)
								}),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return layout.Inset{Left: unit.Dp(8), Right: unit.Dp(8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
										label := material.H6(c.theme, value)
										label.Color = color.NRGBA{R: 0, G: 0, B: 0, A: 255}
										return label.Layout(gtx)
									})
								}),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									btn := material.Button(c.theme, plus, "+")
									btn.Background = color.NRGBA{R: 200, G: 200, B: 200, A: 255}
									return btn.Layout(gtx)
								}),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return layout.Inset{Left: unit.Dp(8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
										btn := material.Button(c.theme, reset, "Reset")
										btn.Background = color.NRGBA{R: 100, G: 149, B: 237, A: 255}
										return btn.Layout(gtx)
									})
								}),
							)
						})
					}),
				)
			})
		})
	})
}

func (c *Controller) updateConfig(mutator func(*config.Config)) {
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

func (c *Controller) showWindow() {
	showWindow(windowTitle)
}

func (c *Controller) hideWindow() {
	go hideWindow(windowTitle)
}

func (c *Controller) toggleWindow() {
	if isWindowVisible(windowTitle) {
		hideWindow(windowTitle)
	} else {
		showWindow(windowTitle)
	}
}

func (c *Controller) confirmQuit() {
	c.showQuitDialog = true
	if c.window != nil {
		c.window.Invalidate()
	}
}

func (c *Controller) quit() {
	c.quitOnce.Do(func() {
		c.cancel()
		if c.tray != nil {
			c.tray.Remove()
		}
		if c.window != nil {
			c.window.Perform(system.ActionClose)
		}
	})
}
