# go_tools

Go工具项目

## 项目结构

```
go_tools/
├── cmd/                    # 应用程序入口
│   ├── server/             # 服务主程序
│   └── video-quality/      # 视频清晰度判断工具
├── internal/               # 内部包（不对外暴露）
│   ├── app/                # 应用层逻辑
│   └── pkg/                # 内部工具包
├── pkg/                    # 可对外暴露的公共包
│   ├── api/                # API定义
│   ├── utils/              # 工具函数
│   └── video/              # 视频处理工具
├── configs/                # 配置文件
├── scripts/                # 脚本文件
├── docs/                   # 文档
└── go.mod                  # Go模块定义
```

## 工具使用

### 视频清晰度判断工具

使用 ffprobe 判断视频文件的清晰度（480p, 720p, 1080p, 2K, 4K等）。

**前置要求：**
- 需要安装 ffmpeg（包含 ffprobe）
- macOS: `brew install ffmpeg`
- Linux: `apt-get install ffmpeg` 或 `yum install ffmpeg`
- Windows: 从 [ffmpeg官网](https://ffmpeg.org/download.html) 下载并添加到PATH

**ffprobe 路径查找：**
工具会自动查找 ffprobe，查找优先级如下：
1. 环境变量 `FFPROBE_PATH` 指定的路径
2. 系统 PATH 中的 `ffprobe`
3. 常见安装路径（如 `/opt/homebrew/bin/ffprobe`、`/usr/local/bin/ffprobe` 等）

如果 ffprobe 不在标准位置，可以通过环境变量指定：
```bash
export FFPROBE_PATH=/custom/path/ffprobe
go run cmd/video-quality/main.go video.mp4
```

**使用方法：**

```bash
# 方式1: 直接运行
go run cmd/video-quality/main.go video.mp4

# 方式2: 使用参数
go run cmd/video-quality/main.go -f video.mp4

# 方式3: 构建后使用
go build -o bin/video-quality ./cmd/video-quality
./bin/video-quality video.mp4
```

**输出示例：**
```
视频文件: video.mp4
分辨率: 1920x1080
清晰度: 1080p
```

## 开发

### 运行

```bash
# 运行服务
go run cmd/server/main.go

# 运行视频清晰度工具
go run cmd/video-quality/main.go video.mp4
```

### 构建

```bash
make build
```

### 测试

```bash
make test
```

## 目录说明

- `cmd/`: 应用程序的主入口，每个子目录对应一个可执行程序
- `internal/`: 私有应用程序和库代码，不允许被其他项目导入
- `pkg/`: 可以被外部应用程序使用的库代码
- `configs/`: 配置文件目录
- `scripts/`: 构建、安装、分析等脚本
- `docs/`: 项目文档

