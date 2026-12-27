package main

import (
	"crypto/sha256"
	"embed"
	"fmt"
	"os"
	"path/filepath"
)

//go:embed payload/*
var payload embed.FS

func studioBytes() ([]byte, error) {
	b, err := payload.ReadFile("payload/studio.exe")
	if err != nil {
		return nil, err
	}
	if fmt.Sprintf("%x", sha256.Sum256(b)) != "713f72169d32dc66806fc2bafd3359a4860ad2f0345b62811a53d4c15fee2b6b" {
		return nil, fmt.Errorf("Bộ cài bị lỗi kiểm tra SHA-256")
	}
	return b, nil
}

// A fresh directory preserves any existing sketch, including custom GPIO edits.
func exportFirmware(parent string) (string, error) {
	d, err := os.MkdirTemp(parent, "MacroPad_Firmware_2.0_")
	if err != nil {
		return "", err
	}
	keep := false
	defer func() {
		if !keep {
			os.RemoveAll(d)
		}
	}()
	folder := filepath.Join(d, "MacroPad_USB")
	if err = os.Mkdir(folder, 0700); err != nil {
		return "", err
	}
	sketch, err := payload.ReadFile("payload/MacroPad_USB.ino")
	if err != nil {
		return "", err
	}
	if err = os.WriteFile(filepath.Join(folder, "MacroPad_USB.ino"), sketch, 0600); err != nil {
		return "", err
	}
	if err = os.WriteFile(filepath.Join(d, "HUONG_DAN_NAP.txt"), []byte("\xef\xbb\xbf"+firmwareHelp), 0600); err != nil {
		return "", err
	}
	keep = true
	return d, nil
}

const firmwareHelp = `MACROPAD STUDIO 2.0 - NẠP FIRMWARE

Chỉ làm khi bo ESP32-C3 chưa được nạp MPS2 hoặc bạn muốn đổi firmware.
Nếu mua bàn phím đã nạp V2.0, bỏ qua bước này.

1. Nếu Studio đang hoạt động, nhấp phải vào icon cạnh đồng hồ và chọn Exit.
2. Cắm ESP32-C3 bằng cáp USB dữ liệu. Thả cả sáu phím khi reset.
3. Mở MacroPad_USB/MacroPad_USB.ino bằng Arduino IDE.
4. Chọn ESP32C3 Dev Module, ESP32 Arduino Core 2.0.17, USB CDC On Boot: Enabled.
5. Chọn đúng COM trong Tools > Port, nhấn Upload. Sau khi nạp, đóng Serial Monitor.
6. Mở lại MacroPad Studio từ Start Menu, bật Test Mode, kiểm tra phím đúng vị trí và lưu cấu hình.

GPIO chính thức: ROW 5, 6; COL 0, 1, 2. Diode cathode hướng về cột.
GPIO2 là chân strapping, nên nhả các phím trong khi khởi động.
Nếu dây của bo khác sơ đồ trên, phải chỉnh thứ tự GPIO tương ứng trước khi nạp.

Không nạp tự động để tránh nạp nhầm bo hoặc ghi đè firmware tùy chỉnh.
`
