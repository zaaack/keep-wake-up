# Keep Wake Up

涓枃 | [English](#english)

涓€涓娇鐢?`Go + Gio + systray` 寮€鍙戠殑 Windows 妗岄潰宸ュ叿銆?
涓昏鍔熻兘锛?
- 甯搁┗绯荤粺鎵樼洏
- 鎸夎瀹氭椂闂撮棿闅旇交鎺ㄩ紶鏍?- 榧犳爣鍏堢Щ鍔ㄨ嫢骞插儚绱狅紝鍐嶅洖鍒板師鍧愭爣
- 鏀寔璁剧疆鏃堕棿闂撮殧鍜屽儚绱犱綅绉?- 閰嶇疆鑷姩淇濆瓨鍒扮敤鎴烽厤缃洰褰?
## 涓枃

### 鍔熻兘璇存槑

搴旂敤鍚姩鍚庝細鍦ㄥ悗鍙版寜閰嶇疆瀹氭椂鎵ц涓€娆￠紶鏍囪交鎺細

1. 璇诲彇褰撳墠榧犳爣鍧愭爣
2. 鍚戞煇涓柟鍚戠Щ鍔ㄦ寚瀹氬儚绱?3. 绔嬪嵆绉诲姩鍥炲師浣嶇疆

榛樿閰嶇疆锛?
- 鏃堕棿闂撮殧锛歚10` 鍒嗛挓
- 鍍忕礌浣嶇Щ锛歚1` 鍍忕礌
- 鍚敤鐘舵€侊細`true`

### 鎵樼洏鑿滃崟

- `绔嬪嵆绉诲姩涓€娆￠紶鏍嘸
- `鍚敤/绂佺敤`
- `鏈€灏忓寲绐楀彛`
- `閫€鍑篳

### 璁剧疆绐楀彛

璁剧疆绐楀彛鏀寔锛?
- 鍚敤/鏆傚仠鑷姩杞绘帹
- 璋冩暣鏃堕棿闂撮殧
- 璋冩暣鍍忕礌浣嶇Щ
- 鎭㈠榛樿鍊?
### 閰嶇疆鏂囦欢

閰嶇疆浼氫繚瀛樺埌鐢ㄦ埛閰嶇疆鐩綍涓嬶細

`keep-wake-up/config.json`

Windows 涓€鑸被浼硷細

`C:\Users\<鐢ㄦ埛鍚?\AppData\Roaming\keep-wake-up\config.json`

### 杩愯瑕佹眰

- Windows
- Go `1.25+`

### 鏋勫缓

```powershell
go build -o .\keep-wake-up.exe .\cmd\keep-wake-up
```

濡傛灉浣犵殑缃戠粶鐜闇€瑕佷唬鐞嗭紝鍙互鍏堣缃細

```powershell
$env:GO111MODULE="on"
$env:GOPROXY="https://goproxy.cn,direct"
```

### 杩愯

```powershell
.\keep-wake-up.exe
```

### 椤圭洰缁撴瀯

```text
cmd/keep-wake-up/      绋嬪簭鍏ュ彛
internal/app/          鎵樼洏銆佺獥鍙?UI銆佸簲鐢ㄦ帶鍒?internal/config/       閰嶇疆璇诲啓
internal/mouse/        榧犳爣绉诲姩鏈嶅姟
icons8-light-50.png    鎵樼洏鍥炬爣婧愭枃浠?```

### 褰撳墠瀹炵幇璇存槑

- 宸插畬鎴愭墭鐩樺父椹?- 宸插畬鎴愯缃獥鍙?- 宸插畬鎴愰厤缃寔涔呭寲
- 宸插畬鎴?Windows 榧犳爣绉诲姩閫昏緫

璇存槑锛?褰撳墠鐗堟湰浣跨敤 `gio` 鐨勫叕寮€ API锛屽凡鏀寔鎵樼洏鎺у埗涓庣獥鍙ｆ渶灏忓寲銆?濡傛灉鍚庣画闇€瑕佲€滃叧闂埌鎵樼洏 / 鎵樼洏鎭㈠绐楀彛鈥濓紝鍙互缁х画琛?Windows 涓撶敤澧炲己瀹炵幇銆?
## English

### Overview

This is a Windows desktop utility built with `Go + gio + systray`.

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
- Settings window built with `gio`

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

This version stays within the public `gio` API surface.
If needed, a later revision can add a stricter 鈥渃lose to tray / restore from tray鈥?Windows-specific workflow.



