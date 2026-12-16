# 记事本 (Notepad)

一款轻量、精美的多用户记事本 Web 应用，支持富文本编辑、标签分类管理、暗色模式、多用户数据隔离，可部署到飞牛NAS、Docker 或直接运行。

## 安装与使用（零基础照着做）

### 0. 先搞懂一件事：它是网页服务

**这个程序没有桌面窗口，也不是双击就弹界面的软件。** 它启动后会在你的电脑上开一个「网站」，你用**浏览器**访问就能用。

- 启动时弹出的**黑色命令行窗口就是服务本体**，用的时候别关它——关掉窗口，网站就停了。
- 双击 `notepad.exe` 之所以「没反应」，是因为它是**后台服务**，不带界面；请用下面 Windows 一节的 `start.bat`，或手动在命令行里启动。
- 第一次打开要**注册**，第一个注册的账号自动成为**超级管理员**。

> 💡 好消息：记事本的前端已经**打包进二进制**里了，而且默认就去 `./www` 找网页，所以只要 `notepad.exe` 和 `www` 文件夹放在一起，**直接启动就能用，不用额外加参数**。

### 1. 选一种安装方式

| 你的情况 | 用哪个方式 | 一句话理由 |
|---|---|---|
| 有一台飞牛 NAS | [飞牛 fnOS](#6-方式五飞牛-fnos应用中心安装包) | 点几下装好，开机自启，手机随时访问 |
| 有 Docker（群晖/威联通/服务器/自己电脑） | [Docker](#5-方式四docker推荐-nas--服务器) | 一条命令，升级方便，数据不丢 |
| Windows 电脑，不想装任何东西 | [Windows](#2-方式一windows) | 解压即用 |
| Mac 电脑 | [macOS](#3-方式二macos) | 解压即用 |
| Linux 服务器 | [Linux](#4-方式三linux) | 解压即用，可配开机自启 |

下载渠道（五种方式都用这里的包）：

| 渠道 | 地址 |
|---|---|
| GitHub Releases（推荐） | <https://github.com/TechFunWay/notepad/releases> —— 各平台压缩包、飞牛 `.fpk`、`docker-compose.yml` |
| Gitee 发行版 | <https://gitee.com/TechFunWay/notepad/releases> —— 国内镜像，产物与 GitHub 一致 |
| Docker 镜像 | `docker pull techfunways/notepad:latest`（amd64 / arm64 多平台） |
| 官网介绍页 | <https://techfunway.wycto.cn/fnapp/notepad> |

**文件名怎么读**：`techfunway-notepad-1.5.0-windows-amd64.zip`

- `windows` / `macos` / `linux` = 系统。**注意本应用 macOS 包名里写的是 `macos`（不是别的应用常用的 `darwin`）**
- `amd64` = Intel/AMD 的 64 位（绝大多数电脑）；`arm64` = ARM 64 位（Apple 芯片 M1/M2/M3/M4、部分 NAS）
- `.zip` 是 Windows 包，`.tar.gz` 是 macOS / Linux 包，`.fpk` 是飞牛安装包
- 本应用文件名格式是 `techfunway-notepad-<版本>-...`（版本号前**没有** `v`）；`1.5.0` 只是举例，**以 Releases 页面最新版本号为准**

### 2. 方式一：Windows

1. **下载** `techfunway-notepad-<版本>-windows-amd64.zip`。
2. **解压**：右键压缩包 → 解压到当前文件夹。**不要在压缩包里直接双击运行**，必须先解压。解压后目录里应该有这几样，**`notepad.exe` 和 `www` 文件夹一个都不能少、不能分开**：

   ```
   techfunway-notepad-1.5.0-windows-amd64\
   ├── notepad.exe      ← 后端服务（前端已内嵌）
   ├── www\             ← 前端网页，缺了浏览器只会显示 404
   └── start.bat        ← 双击它就能启动（推荐）
   ```

3. **启动（推荐）**：**直接双击 `start.bat`**。它会打开服务；再在浏览器里访问地址即可。

   > 如果你的包是旧版本、里面没有 `start.bat`，自己新建一个：右键 → 新建 → 文本文档 → 粘贴下面内容 → 保存 → 把文件名连同扩展名改成 `start.bat`：
   >
   > ```bat
   > @echo off
   > cd /d "%~dp0"
   > start "" http://localhost:8904
   > notepad.exe
   > pause
   > ```
   >
   > 四行的意思：`cd /d "%~dp0"` 切到脚本所在目录；`start` 打开浏览器；第三行启动服务（记事本默认数据放 `data`、网页在 `www`，不用加参数）；`pause` 让窗口在出错时不闪退，方便看报错。

4. **或者手动启动**：在解压目录的地址栏输入 `cmd` 回车（在该目录打开命令行），然后输入：

   ```bat
   notepad.exe
   ```

   > Windows 里要写 `notepad.exe`，**不要写 `./notepad`**（`./` 是 macOS / Linux 的写法）。
5. **成功的样子**：窗口里出现下面这句就是启动成功了：

   ```
   记事本已启动，访问地址：http://0.0.0.0:8904
   ```

6. **打开使用**：浏览器地址栏输入 <http://localhost:8904>，先点「注册」建管理员账号。
7. **关闭服务**：在那个黑色窗口按 `Ctrl + C`，或直接关掉窗口。
8. **让手机也能访问**：见[常见问题](#9-常见问题)里的「手机怎么访问」。

### 3. 方式二：macOS

1. **先看芯片**：苹果菜单 → 关于本机 → 「芯片」一栏。`Apple M1 / M2 / M3 / M4` 下载 `macos-arm64`；`Intel` 下载 `macos-amd64`。
2. **解压**：双击 `.tar.gz` 自动解压出同名文件夹。
3. **第一次运行会被系统拦住**（应用未签名，属正常现象）：右键点 `notepad` 文件 → 打开 → 再点「打开」；或在「终端」执行一次 `xattr -d com.apple.quarantine ./notepad`。
4. **启动**：打开「终端」，`cd` 到解压出来的目录，执行下面任意一条：

   ```bash
   ./start.sh        # 包里自带的启动脚本（推荐）
   # 或者直接跑二进制
   ./notepad
   ```

   > 偷懒写法：在访达里把文件夹拖进终端窗口，会自动填好路径。
5. **打开使用**：浏览器访问 <http://localhost:8904>。

### 4. 方式三：Linux

1. **看架构**：`uname -m` —— `x86_64` 用 `linux-amd64`，`aarch64` 用 `linux-arm64`。
2. **解压并赋权**：

   ```bash
   tar -xzf techfunway-notepad-<版本>-linux-amd64.tar.gz
   cd techfunway-notepad-<版本>-linux-amd64
   chmod +x notepad      # 不写这步会报 Permission denied
   ```

3. **前台试跑**：`./notepad`，浏览器能打开就说明没问题，`Ctrl + C` 停掉。
4. **后台常驻（systemd）**：新建 `/etc/systemd/system/notepad.service`：

   ```ini
   [Unit]
   Description=Notepad 记事本
    After=network.target

   [Service]
   Type=simple
   WorkingDirectory=/opt/notepad
   ExecStart=/opt/notepad/notepad -data-dir /opt/notepad/data -web-dir /opt/notepad/www
   Restart=always
   RestartSec=3
    User=notepad

   [Install]
   WantedBy=multi-user.target
   ```

   ```bash
   sudo systemctl daemon-reload
   sudo systemctl enable --now notepad
   sudo systemctl status notepad      # 看是否 active (running)
   ```

5. **放行端口**：`sudo ufw allow 8904/tcp`（Debian/Ubuntu）或 `sudo firewall-cmd --add-port=8904/tcp --permanent && sudo firewall-cmd --reload`（CentOS/RHEL）。

### 5. 方式四：Docker（推荐 NAS / 服务器）

1. **先装 Docker**：Windows / macOS 装 [Docker Desktop](https://www.docker.com/products/docker-desktop/)，Linux 用 `curl -fsSL https://get.docker.com | sh`。装完等托盘图标变绿，或 `docker info` 能正常输出再继续。
2. **推荐用 compose**：发行目录里已经带了一份 `docker-compose.yml`，进入该目录 `docker compose up -d` 即可；下面是等价内容：

   ```yaml
   version: '3.8'
   services:
     notepad:
       image: techfunways/notepad:latest
       container_name: notepad
       ports:
         - "8904:8904"          # 左边是本机端口，右边是容器内端口，别改右边
       volumes:
         - ./data:/app/data      # 数据目录，映射到当前目录下的 data/
       environment:
         - PORT=8904
         - DB_PATH=/app/data/notepad.db
         - JWT_SECRET=change-me-in-production   # 登录签名密钥，建议改成一串自己的随机字符
         - TZ=Asia/Shanghai
       restart: unless-stopped
   ```

   ```bash
   docker compose up -d        # 启动
   docker compose logs -f      # 看日志，Ctrl+C 退出查看（不会停服务）
   docker compose down         # 停止（数据在 ./data 里，不会丢）
   docker compose pull && docker compose up -d   # 升级
   ```

   > 镜像里前端也已内嵌，Docker 不需要另外放 `www` 或加 `-web-dir`。
3. **或者一条命令**：

   ```bash
   docker run -d --name notepad \
     -p 8904:8904 \
     -v /你的路径/notepad-data:/app/data \
     -e PORT=8904 -e DB_PATH=/app/data/notepad.db -e JWT_SECRET=change-me-in-production -e TZ=Asia/Shanghai \
     --restart unless-stopped \
     techfunways/notepad:latest
   ```

4. **端口被占用**：改冒号**左边**的数字，例如 `-p 18904:8904`，然后访问 `http://localhost:18904`。改右边（容器内端口）会导致打不开，这是最常见的错误。
5. **数据在哪**：compose 用相对路径 `./data` 就是当前目录下的 `data/`；换命名卷的话，`docker volume inspect <卷名>` 能看到宿主机实际路径。**删容器不丢数据，删卷才丢。**

### 6. 方式五：飞牛 fnOS（应用中心安装包）

1. **看 CPU 架构**：飞牛「系统设置 → 关于」里看处理器。Intel / AMD 选 `x86`，ARM 选 `arm64`。
2. **下载** `techfunway-notepad_v<版本>_x86.fpk` 或 `techfunway-notepad_v<版本>_arm64.fpk`。
3. **安装**：飞牛桌面 → 应用中心 → 右上角「手动安装」→ 选择下载的 `.fpk` → 等待完成。
4. **打开**：装好后桌面出现「记事本」图标，点开即用。走飞牛统一网关，**不用记端口、不用自己输地址**。
5. **登录**：可以点「使用飞牛 NAS 登录」，也可以普通账号密码注册登录。
6. **数据位置**：存在飞牛的应用数据目录，**卸载应用不会删数据**，重装 / 升级都不丢。

### 7. 启动参数逐项说明

用 `notepad.exe -h`（macOS / Linux 用 `./notepad -h`）可以打印参数帮助。

| 参数 | 默认值 | 是干什么的 | 什么时候需要改 |
|---|---|---|---|
| `-port` | `8904` | 服务监听哪个端口，就是浏览器地址里 `:` 后面那个数字 | 端口被别的软件占用时改，例如 `-port 18904`，然后访问 `http://localhost:18904` |
| `-data-dir` | `./data` | **所有数据都放这个文件夹**：数据库、上传的文件、日志 | 想把数据放到别的盘（如 NAS 存储空间、D 盘）时改 |
| `-web-dir` | `./www` | 前端网页所在目录。默认就去 `./www` 找 | 一般**不用改**；只有你把 `www` 挪到别处才需要指过去 |
| `-upload-dir` | `<数据目录>/upload` | 单独指定上传文件的存放位置 | 想把附件和数据库分开放时改 |
| `-share-dirs` | 空 | 额外共享给应用的本地目录列表，**多个目录用冒号 `:` 分隔**，例如 `/data/notes:/mnt/photos` | 想把服务器上别的文件夹也接进来时填；一般不用管 |
| `-fnos-app` | 关 | 以飞牛统一网关模式运行（走 Unix Socket） | **只在飞牛上由安装包自动加**，手动部署不要用 |
| `-gateway-socket` | 空 | 飞牛网关 Socket 路径（配合 `-fnos-app`） | 同上，飞牛安装包自动填 |
| `-gateway-prefix` | `/app/techfunway-notepad` | 飞牛网关路径前缀（配合 `-fnos-app`） | 同上，一般不改 |
| `-h` | — | 打印参数帮助后退出 | 忘了参数怎么写 |

> 记事本**没有** `-reset-password` 这类参数；忘记管理员密码请用下面的 `recover-admin` 命令（见[常见问题](#9-常见问题)）。

**环境变量对照表**：同名环境变量优先级**高于**命令行参数（Docker 里就是靠它传参）。

| 环境变量 | 对应参数 | 说明 |
|---|---|---|
| `PORT` | `-port` | 监听端口 |
| `DATA_DIR` | `-data-dir` | 数据目录 |
| `DB_PATH` | 无 | 直接指定数据库文件路径（默认 `<数据目录>/notepad.db`） |
| `JWT_SECRET` | 无 | 登录签名密钥；不设会自动生成并保存在数据目录，设了则以它为准 |
| `WEB_DIR` | `-web-dir` | 前端目录 |
| `UPLOAD_DIR` | `-upload-dir` | 上传目录 |
| `SHARE_DIRS` | `-share-dirs` | 共享目录列表（冒号分隔） |

**常用组合示例**（每条都写明做了什么）：

```bat
:: Windows：换成 18904 端口，数据放 D 盘（避开系统盘）
notepad.exe -port 18904 -data-dir D:\notepad-data
```

```bash
# macOS / Linux：换端口 + 把 www 指到自定义目录
./notepad -port 18904 -data-dir ./data -web-dir ./www
```

### 8. 数据存在哪、怎么备份、怎么升级

数据全部在 `-data-dir` 指定的目录里（默认 `./data`）：

```
data/
├── notepad.db        ← 数据库（账号、笔记、标签、配置全在这）
├── upload/           ← 上传的图片与附件
├── logs/             ← 运行日志
└── .jwt_secret       ← 自动生成的登录签名密钥（别删，删了所有已登录设备会被登出）
```

- **备份**：停服务后把整个 `data` 目录复制走即可；应用内也支持导出 / 备份下载（`.db` 文件）。
- **恢复**：应用内「备份 → 恢复」可以从**本地上传**一个 `.db` 备份文件恢复，恢复前会自动做一次安全快照，失败不会改动现有数据。换电脑迁移就用这个。
- **升级**：替换掉 `notepad` 二进制与 `www` 目录（Docker 用 `docker compose pull && up -d`），**`data` 目录一个字都不要动**，数据库会自动迁移升级，数据不会丢。

### 9. 常见问题

**① 双击 `notepad.exe` 没反应 / 窗口一闪就没了**
→ 它是后台服务，不是桌面软件，双击不带界面。请用 `start.bat` 启动；想看报错就在该目录开命令行运行 `notepad.exe`，窗口会停住并打印错误。

**② 能启动，但浏览器打开显示 `404 page not found`**
→ 一般是 `www` 文件夹没和 `notepad.exe` 放在同一级目录。把 `www` 整个目录放回去再启动；如果自己挪过位置，用 `-web-dir` 指过去。

**③ 提示端口被占用（`address already in use`）**
→ 8904 被别的程序占了。换一个端口启动：`notepad.exe -port 18904`，然后访问 `http://localhost:18904`。

**④ 忘记管理员密码**
→ 记事本用命令行重置：**先停掉正在运行的服务**，在程序所在目录执行 `./notepad recover-admin`（Windows 用 `notepad.exe recover-admin`），会提示 `Enter new password:`，输入新密码（至少 6 位）回车即可。若数据目录不是默认的 `./data`，先设 `DATA_DIR` 环境变量指向它。另外 `./notepad find-admin` 可以查管理员用户名、`./notepad list-users` 列出所有用户。

**⑤ 手机怎么访问**
→ 手机和电脑连**同一个 WiFi**，在手机浏览器打开 `http://<电脑的局域网IP>:8904`，例如 `http://192.168.1.10:8904`。查本机 IP：Windows 命令行输入 `ipconfig`，找「IPv4 地址」；macOS / Linux 用 `ifconfig` 或 `ip addr`。

**⑥ Windows 防火墙拦住 / 手机打不开**
→ 第一次启动时如果弹出「是否允许访问网络」，一定要点**允许**。已经点了拒绝的话，去「Windows 安全中心 → 防火墙和网络保护 → 允许应用通过防火墙」里把 `notepad.exe` 勾上（专用网络即可）。

**⑦ 升级会不会丢数据**
→ 不会，只要不动 `data` 目录。升级只替换程序与前端文件。


## 技术栈

- **前端**: Vue 3 + Element Plus + Vite
- **后端**: Go + Gin + SQLite (modernc.org/sqlite, 纯 Go 无 CGO)
- **认证**: JWT + bcrypt

## 功能特性

- 笔记的创建、编辑、删除、搜索
- 多用户注册登录，数据完全隔离
- 管理员管理用户和系统配置
- 三组安全问题找回密码（找回时需全部答对）
- 终端命令恢复管理员账号
- 一条数据一个配置项，管理员可控制是否允许注册等
- 首个注册用户自动成为超级管理员（唯一）
- 数据库自动迁移，支持版本升级

## 界面预览

### 写作工作台

![写作工作台](docs/screenshots/01-writing-workspace.png)

### 全部笔记

![全部笔记](docs/screenshots/02-notes-library.png)

### 深色模式

![深色模式](docs/screenshots/03-dark-mode.png)

### 手机端

<p align="center">
  <img src="docs/screenshots/04-mobile-writing.png" width="390" alt="手机端工作台">
</p>

## 终端命令

```bash
# 查看管理员用户名
./notepad find-admin

# 重置管理员密码
./notepad recover-admin

# 列出所有用户
./notepad list-users
```

## 从源码构建

```bash
# 前置要求: Go 1.22+, Node.js 20+

# 完整构建（前端+后端+FPK）
make build-fpk

# 或使用 Makefile
make build          # 当前平台
make cross-compile  # 多平台交叉编译
make build-fpk      # 飞牛 FPK 包
```

构建产物输出到 `release/<version>/` 目录。

## 项目结构

```
├── server/              # Go 后端
│   ├── main.go          # 入口（服务器/CLI）
│   ├── cmd/             # 服务启动 + CLI 命令
│   ├── config/          # 配置加载
│   ├── database/        # SQLite + 迁移
│   ├── model/           # 数据模型
│   ├── handler/         # API 处理器
│   ├── middleware/       # 认证/CORS
│   ├── auth/            # JWT 工具
│   ├── router/          # 路由注册
│   └── static/          # 嵌入前端资源
├── web/                 # Vue 3 前端
│   └── src/
│       ├── views/       # 页面视图
│       ├── components/  # 布局组件
│       ├── stores/      # Pinia 状态
│       ├── api/         # API 调用
│       └── router/      # 前端路由
├── scripts/             # 构建脚本
│   ├── build-all.sh     # 多平台编译
│   ├── build-fnpack.sh  # 飞牛 FPK 打包
│   └── build-docker.sh  # Docker 镜像
├── fnpack/              # 飞牛 FPK 模板
├── VERSION              # 版本号
├── Makefile             # 构建入口
└── Dockerfile           # Docker 多阶段构建
```

## 升级

数据库支持自动迁移。升级时只需替换二进制文件或更新 Docker 镜像，数据库会自动升级到最新版本。

## License

MIT

## 支持作者

如果记事本帮到了你，欢迎微信扫码请作者喝杯咖啡——金额随意，1 元也是心意：

<p align="center">
  <img src="docs/donate-wechat.png" alt="微信收款码" width="240" />
</p>

应用内的赞赏入口（启动弹窗、顶部横幅、右下角支持按钮）随时可用；支持记录按版本号记忆，升级到新版本后会再次提醒。支持完全自愿，不支付不影响任何功能。
