# Keep Wake Up

中文 | [English](#english)

一个使用 `Go + gogpu/ui + gogpu/systray` 开发的 Windows 桌面工具。

主要功能：

- 常驻系统托盘
- 按设定时间间隔轻推鼠标
- 鼠标先移动若干像素，再回到原坐标
- 支持设置时间间隔和像素位移
- 配置自动保存到用户配置目录

## 中文

### 功能说明

应用启动后会在后台按配置定时执行一次鼠标轻推：

1. 读取当前鼠标坐标
2. 向某个方向移动指定像素
3. 立即移动回原位置

默认配置：

- 时间间隔：`10` 分钟
- 像素位移：`1` 像素
- 启用状态：`true`

### 托盘菜单

- `立即移动一次鼠标`
- `启用/禁用`
- `最小化窗口`
- `退出`

### 设置窗口

设置窗口支持：

- 启用/暂停自动轻推
- 调整时间间隔
- 调整像素位移
- 恢复默认值

### 配置文件

配置会保存到用户配置目录下：

`keep-wake-up/config.json`

Windows 一般类似：

`C:\Users\<用户名>\AppData\Roaming\keep-wake-up\config.json`

### 运行要求

- Windows
- Go `1.25+`

### 构建

```powershell
go build -o .\keep-wake-up.exe .\cmd\keep-wake-up
```

如果你的网络环境需要代理，可以先设置：

```powershell
$env:GO111MODULE="on"
$env:GOPROXY="https://goproxy.cn,direct"
```

### 运行

```powershell
.\keep-wake-up.exe
```

### 项目结构

```text
cmd/keep-wake-up/      程序入口
internal/app/          托盘、窗口 UI、应用控制
internal/config/       配置读写
internal/mouse/        鼠标移动服务
icons8-light-50.png    托盘图标源文件
```

### 当前实现说明

- 已完成托盘常驻
- 已完成设置窗口
- 已完成配置持久化
- 已完成 Windows 鼠标移动逻辑

说明：
当前版本使用 `gogpu` 的公开 API，已支持托盘控制与窗口最小化。
如果后续需要“关闭到托盘 / 托盘恢复窗口”，可以继续补 Windows 专用增强实现。

## English

### Overview

This is a Windows desktop utility built with `Go + gogpu/ui + gogpu/systray`.

It keeps the machine awake by nudging the mouse at a configurable interval:

1. Read the current cursor position
2. Move the cursor by a small pixel offset
3. Move it back immediately

Default settings:

- Interval: `10` minutes
- Pixel offset: `1` pixel
- Enabled: `true`

### Features

- System tray application
- Configurable interval
- Configurable pixel offset
- Persistent config file
- Settings window built with `gogpu/ui`

### Tray Menu

- `Nudge mouse now`
- `Enable / Disable`
- `Minimize window`
- `Quit`

### Settings Window

The settings window allows you to:

- Enable or pause the background nudge task
- Change the interval
- Change the pixel offset
- Reset values to defaults

### Config File

Configuration is stored in the user config directory:

`keep-wake-up/config.json`

On Windows it is typically:

`C:\Users\<User>\AppData\Roaming\keep-wake-up\config.json`

### Requirements

- Windows
- Go `1.25+`

### Build

```powershell
go build -o .\keep-wake-up.exe .\cmd\keep-wake-up
```

If you need a Go proxy:

```powershell
$env:GO111MODULE="on"
$env:GOPROXY="https://goproxy.cn,direct"
```

### Run

```powershell
.\keep-wake-up.exe
```

### Project Layout

```text
cmd/keep-wake-up/      application entrypoint
internal/app/          tray, UI, controller
internal/config/       config load/save
internal/mouse/        mouse nudge service
icons8-light-50.png    tray icon source
```

### Notes

- Tray integration is implemented
- Settings window is implemented
- Config persistence is implemented
- Windows mouse movement logic is implemented

This version stays within the public `gogpu` API surface.
If needed, a later revision can add a stricter “close to tray / restore from tray” Windows-specific workflow.
