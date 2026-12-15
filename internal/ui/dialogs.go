package ui

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/loveforge/loveforge/internal/project"
	"github.com/loveforge/loveforge/templates"
)

func (a *App) dialogs(c *ui.Context) {
	if a.dlgNew {
		ui.Modal(c, &a.dlgNew, func() {
			t := c.Theme()
			ui.Column(c).Width(520).Padding(20).Gap(10).Background(t.Surface).Radius(10).Border(1, t.Border).Children(func() {
				ui.Text(c, "New project").Bold().FontSize(20)
				ui.Text(c, "Pick a starter. The folder must be empty.").FontSize(12).TextColor(t.TextMuted)
				textField(c, "Project name", &a.newName, func() {})
				textField(c, "Folder", &a.newDir, func() {})
				ui.Row(c).Gap(6).Children(func() {
					if ui.Button(c, "Browse...").Clicked() {
						a.pickFolder(&a.newDir)
					}
					ui.Text(c, "Absolute path, or relative to the current directory.").FontSize(11).TextColor(t.TextMuted)
				})
				labels := []string{}
				byLabel := map[string]string{}
				for _, id := range templates.Names() {
					label := templates.DisplayName(id)
					labels = append(labels, label)
					byLabel[label] = id
				}
				cur := templates.DisplayName(a.newTemplate)
				ui.Select(c, &cur, labels).Label("Template").OnChange(func() {
					if id, ok := byLabel[cur]; ok {
						a.newTemplate = id
					}
				})
				ui.Row(c).Gap(8).Children(func() {
					ui.Spacer(c)
					if ui.Button(c, "Cancel").Clicked() {
						a.dlgNew = false
					}
					if ui.PrimaryButton(c, "Create project").Clicked() {
						a.createProject()
					}
				})
			})
		})
	}
	if a.dlgScene {
		ui.Modal(c, &a.dlgScene, func() {
			t := c.Theme()
			ui.Column(c).Width(460).Padding(20).Gap(8).Background(t.Surface).Radius(10).Border(1, t.Border).Children(func() {
				ui.Text(c, "New scene").Bold().FontSize(20)
				textField(c, "ID", &a.sceneForm.ID, func() {})
				textField(c, "Name", &a.sceneForm.Name, func() {})
				ui.Row(c).Gap(8).Children(func() {
					ui.NumberInput(c, &a.sceneForm.W, 4, 512, 1).Label("Width").Grow(1)
					ui.NumberInput(c, &a.sceneForm.H, 4, 512, 1).Label("Height").Grow(1)
					ui.NumberInput(c, &a.sceneForm.Tile, 8, 64, 1).Label("Tile size").Grow(1)
				})
				ui.Text(c, "The new scene gets Ground, Decor, Collision and Foreground layers.").FontSize(11).TextColor(t.TextMuted).Wrap()
				ui.Row(c).Gap(8).Children(func() {
					ui.Spacer(c)
					if ui.Button(c, "Cancel").Clicked() {
						a.dlgScene = false
					}
					if ui.PrimaryButton(c, "Create scene").Clicked() {
						a.createScene()
					}
				})
			})
		})
	}
	if a.dlgExport {
		ui.Modal(c, &a.dlgExport, func() {
			t := c.Theme()
			ui.Column(c).Width(620).Padding(20).Gap(8).Background(t.Surface).Radius(10).Border(1, t.Border).Children(func() {
				ui.Text(c, "Export").Bold().FontSize(20)
				ui.Text(c, "Targets: love, windows, linux, android (comma separated).").FontSize(12).TextColor(t.TextMuted)
				textField(c, "Targets", &a.exportForm.Targets, func() {})
				ui.Row(c).Gap(6).Children(func() {
					textField(c, "Output folder", &a.exportForm.OutDir, func() {})
					if ui.Button(c, "Browse...").Clicked() {
						a.pickFolder(&a.exportForm.OutDir)
					}
				})
				ui.Divider(c)
				ui.Tabs(c, &a.exportTab, "Windows", "Linux", "Android")
				switch a.exportTab {
				case 1:
					textField(c, "LÖVE 11.5 Linux binary", &a.exportForm.LoveBin, func() {})
					textField(c, "Extra libraries folder (optional)", &a.exportForm.LibsDir, func() {})
					textField(c, "appimagetool (optional)", &a.exportForm.AppImage, func() {})
					textField(c, "AppImage icon PNG (optional)", &a.exportForm.LinuxIcon, func() {})
					ui.Text(c, "Linux exports an ELF fused game, a .tar.gz and, when appimagetool is provided, an AppImage.").FontSize(11).TextColor(t.TextMuted).Wrap()
				case 2:
					textField(c, "love-android checkout", &a.exportForm.AndroidDir, func() {})
					ui.Row(c).Gap(8).Children(func() {
						textField(c, "Android SDK", &a.exportForm.SDK, func() {})
						textField(c, "Android NDK", &a.exportForm.NDK, func() {})
					})
					ui.Row(c).Gap(8).Children(func() {
						textField(c, "Keystore", &a.exportForm.Keystore, func() {})
						textField(c, "Key alias", &a.exportForm.Alias, func() {})
					})
					ui.Checkbox(c, &a.exportForm.AllowUnsigned, "Allow unsigned APK")
					ui.Text(c, "Signing passwords come from LOVEFORGE_ANDROID_STORE_PASSWORD and LOVEFORGE_ANDROID_KEY_PASSWORD.").FontSize(11).TextColor(t.TextMuted).Wrap()
				default:
					textField(c, "LÖVE 11.5 Windows zip or folder", &a.exportForm.LoveZip, func() {})
					textField(c, "Icon (.ico, optional)", &a.exportForm.Icon, func() {})
					textField(c, "rcedit.exe (optional)", &a.exportForm.Rcedit, func() {})
					ui.Text(c, "Windows exports a fused .exe built from the official LÖVE 11.5 package.").FontSize(11).TextColor(t.TextMuted).Wrap()
				}
				status := "Ready. Exports are written into the output folder."
				if len(a.exportForm.Log) > 0 {
					lines := a.exportForm.Log
					if len(lines) > 2 {
						lines = lines[len(lines)-2:]
					}
					status = strings.Join(lines, "  ·  ")
				}
				if a.exportForm.Busy {
					status = "Building..."
				}
				ui.Text(c, status).FontSize(11).TextColor(t.TextMuted).Wrap()
				ui.Row(c).Gap(8).Children(func() {
					ui.Spacer(c)
					if ui.Button(c, "Close").Clicked() && !a.exportForm.Busy {
						a.dlgExport = false
					}
					if ui.PrimaryButton(c, "Build").Disabled(a.exportForm.Busy).Clicked() {
						a.export()
					}
				})
			})
		})
	}
	if a.dlgProject && a.proj != nil {
		ui.Modal(c, &a.dlgProject, func() {
			t := c.Theme()
			ui.Column(c).Width(500).Padding(20).Gap(8).Background(t.Surface).Radius(10).Border(1, t.Border).Children(func() {
				ui.Text(c, "Project settings").Bold().FontSize(20)
				textField(c, "Project name", &a.proj.Name, func() { a.dirty = true })
				textField(c, "Window title", &a.proj.Display.Title, func() { a.dirty = true })
				w := float64(a.proj.Display.Width)
				h := float64(a.proj.Display.Height)
				ui.Row(c).Gap(8).Children(func() {
					if ui.NumberInput(c, &w, 64, 3840, 1).Label("Width").Grow(1).Changed() {
						a.proj.Display.Width = int(w)
						a.dirty = true
					}
					if ui.NumberInput(c, &h, 64, 2160, 1).Label("Height").Grow(1).Changed() {
						a.proj.Display.Height = int(h)
						a.dirty = true
					}
				})
				mode := a.proj.Display.Mode
				if ui.Select(c, &mode, []string{"integer", "stretch", "pixel-perfect"}).Label("Scaling mode").Changed() {
					a.proj.Display.Mode = mode
					a.dirty = true
				}
				textField(c, "Background (#rrggbb)", &a.proj.Display.Background, func() { a.dirty = true; a.canvasDirty = true })
				ts := float64(a.proj.TileSize)
				if ui.NumberInput(c, &ts, 8, 128, 1).Label("Default tile size").Changed() {
					a.proj.TileSize = int(ts)
					a.dirty = true
				}
				start := a.proj.StartScene
				if ui.Select(c, &start, a.scenes).Label("Start scene").Changed() {
					a.proj.StartScene = start
					a.dirty = true
				}
				ui.Row(c).Gap(8).Children(func() {
					ui.Spacer(c)
					if ui.Button(c, "Done").Clicked() {
						a.dlgProject = false
					}
				})
			})
		})
	}
	if a.dlgSettings {
		ui.Modal(c, &a.dlgSettings, func() {
			t := c.Theme()
			f := &a.settingsForm
			ui.Column(c).Width(520).Padding(20).Gap(8).Background(t.Surface).Radius(10).Border(1, t.Border).Children(func() {
				ui.Text(c, "App settings").Bold().FontSize(20)
				ui.Text(c, "Stored in ~/.config/loveforge/settings.json — applies to every project on this machine.").FontSize(12).TextColor(t.TextMuted).Wrap()
				textField(c, "LÖVE executable (blank = LOVE env / PATH)", &f.LovePath, func() {})
				if ui.Button(c, "Browse for love…").Clicked() {
					a.pickFile(&f.LovePath, "Choose love executable")
				}
				tool := f.DefaultTool
				if ui.Select(c, &tool, []string{"select", "brush", "bucket", "rect", "eraser", "pick", "stamp", "trigger"}).Label("Default tool").Changed() {
					f.DefaultTool = tool
				}
				ui.Toggle(c, &f.ShowGrid, "Show grid at launch")
				ui.Toggle(c, &f.Snap, "Snap to grid at launch")
				ui.Toggle(c, &f.AutoCompile, "Compile event sheets on save")
				ui.Toggle(c, &f.ConfirmDelete, "Confirm before deleting")
				ui.Text(c, "Play and Export always compile, even with auto-compile off.").FontSize(11).TextColor(t.TextMuted).Wrap()
				acc := f.Accent
				if ui.Select(c, &acc, accentNames).Label("Accent color").Changed() {
					f.Accent = acc
				}
				w := float64(f.WindowW)
				h := float64(f.WindowH)
				if w <= 0 {
					w = 1280
				}
				if h <= 0 {
					h = 820
				}
				ui.Row(c).Gap(8).Children(func() {
					if ui.NumberInput(c, &w, 900, 3840, 10).Label("Window width").Grow(1).Changed() {
						f.WindowW = int(w)
					}
					if ui.NumberInput(c, &h, 560, 2160, 10).Label("Window height").Grow(1).Changed() {
						f.WindowH = int(h)
					}
					f.WindowW, f.WindowH = int(w), int(h)
				})
				ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
					ui.Text(c, fmt.Sprintf("Recent projects: %d", len(f.RecentProjects))).FontSize(12)
					if ui.Button(c, "Clear").Clicked() {
						f.RecentProjects = nil
					}
				})
				ui.Row(c).Gap(8).Children(func() {
					ui.Spacer(c)
					if ui.Button(c, "Cancel").Clicked() {
						a.dlgSettings = false
					}
					if ui.PrimaryButton(c, "Save settings").Clicked() {
						a.settings = *f
						a.themeCacheName = ""
						a.applySettings()
						a.saveSettings()
						a.dlgSettings = false
						a.logf("Settings saved")
					}
				})
			})
		})
	}
	if a.dlgConfirm {
		ui.Modal(c, &a.dlgConfirm, func() {
			t := c.Theme()
			ui.Column(c).Width(420).Padding(20).Gap(10).Background(t.Surface).Radius(10).Border(1, t.Border).Children(func() {
				ui.Text(c, "Are you sure?").Bold().FontSize(18)
				ui.Text(c, a.confirmMsg).FontSize(12).TextColor(t.TextMuted).Wrap()
				ui.Row(c).Gap(8).Children(func() {
					ui.Spacer(c)
					if ui.Button(c, "Cancel").Clicked() {
						a.dlgConfirm = false
						a.confirmFn = nil
					}
					if ui.PrimaryButton(c, "Delete").Clicked() {
						fn := a.confirmFn
						a.dlgConfirm = false
						a.confirmFn = nil
						if fn != nil {
							fn()
						}
					}
				})
			})
		})
	}
}
func (a *App) createScene() {
	if a.proj == nil {
		return
	}
	id := project.Slugify(a.sceneForm.ID)
	if id == "" {
		id = project.Slugify(a.sceneForm.Name)
	}
	if id == "" {
		a.errorf("Scene ID is required")
		return
	}
	name := strings.TrimSpace(a.sceneForm.Name)
	if name == "" {
		name = id
	}
	rel := "scenes/" + id + ".json"
	sc := project.NewScene(id, name, int(a.sceneForm.W), int(a.sceneForm.H), int(a.sceneForm.Tile))
	if err := a.proj.SaveScene(rel, sc); err != nil {
		a.errorf("create scene: %v", err)
		return
	}
	a.scenes = append(a.scenes, rel)
	a.dlgScene = false
	a.loadScene(rel)
	a.logf("Created scene %s", name)
}

func (a *App) pickFolder(dst *string) {
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Title:     "Choose folder",
			Directory: true,
			Parent:    a.win,
		})
		if err != nil || len(paths) == 0 {
			return
		}
		a.win.Update(func() { *dst = paths[0] })
	}()
}

func (a *App) pickFile(dst *string, title string, exts ...string) {
	filters := []mygo.FileFilter{}
	if len(exts) > 0 {
		filters = append(filters, mygo.FileFilter{Name: "Files", Extensions: exts})
	}
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Title:   title,
			Parent:  a.win,
			Filters: filters,
		})
		if err != nil || len(paths) == 0 {
			return
		}
		a.win.Update(func() { *dst = paths[0] })
	}()
}

func (a *App) exportLogf(format string, args ...any) {
	a.exportForm.Log = append(a.exportForm.Log, fmt.Sprintf(format, args...))
}

func relTo(root, path string) string {
	if path == "" {
		return ""
	}
	if r, err := filepath.Rel(root, path); err == nil && !strings.HasPrefix(r, "..") {
		return r
	}
	return path
}
