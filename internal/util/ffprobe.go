package util

import "runtime"

func FFProbeDownloadInfo() (url string, filename string) {
	switch runtime.GOOS {
	case "windows":
		return ffprobeURLWindows(), TempPathOf("ffprobe.exe")
	case "linux":
		return ffprobeURLLinux(), TempPathOf("ffprobe")
	case "darwin":
		return ffprobeURLDarwin(), TempPathOf("ffprobe")
	}
	return "", ""
}

func ffprobeURLWindows() string {
	switch runtime.GOARCH {
	case "amd64":
		return "https://github.com/descriptinc/ffmpeg-ffprobe-static/releases/download/b6.1.2-rc.1/ffprobe-win32-x64"
	case "386":
		return "https://github.com/eugeneware/ffmpeg-static/releases/download/b6.0/ffprobe-win32-ia32"
	default:
		return ""
	}
}

func ffprobeURLLinux() string {
	switch runtime.GOARCH {
	case "amd64":
		return "https://github.com/descriptinc/ffmpeg-ffprobe-static/releases/download/b6.1.2-rc.1/ffprobe-linux-x64"
	case "386":
		return "https://github.com/eugeneware/ffmpeg-static/releases/download/b6.0/ffprobe-linux-ia32"
	case "arm":
		return "https://github.com/eugeneware/ffmpeg-static/releases/download/b6.0/ffprobe-linux-arm"
	case "arm64":
		return "https://github.com/descriptinc/ffmpeg-ffprobe-static/releases/download/b6.1.2-rc.1/ffprobe-linux-arm64"
	default:
		return ""
	}
}

func ffprobeURLDarwin() string {
	switch runtime.GOARCH {
	case "amd64":
		return "https://github.com/descriptinc/ffmpeg-ffprobe-static/releases/download/b6.1.2-rc.1/ffprobe-darwin-arm64"
	case "arm64":
		return "https://github.com/descriptinc/ffmpeg-ffprobe-static/releases/download/b6.1.2-rc.1/ffprobe-darwin-x64"
	default:
		return ""
	}
}
