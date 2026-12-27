# MacroPad Studio

USB Macro Pad 2×3 cho ESP32-C3 Super Mini và Windows 10/11 x64. Cấu hình cục bộ, tự chuyển chức năng theo ứng dụng hoặc website đang sử dụng.

## Tải bản cài đặt V2.0

**[Tải MacroPad Studio V2.0](https://github.com/TranQuyet2207/MacroPad-Studio/releases/latest)**

Tải tệp `MacroPad_Studio_V2.0_User.zip` tại mục Assets, giải nén và đọc `BAT_DAU.txt`. Chạy `MacroPad_Studio_Setup.exe`.

- Nếu Macro Pad đã được nạp firmware V2.0, chọn **Cài đặt**.
- Nếu chưa nạp, chọn **Lấy firmware Arduino**.
- Chọn Chrome hoặc Edge. Cài tiện ích một lần bằng Developer mode → Load unpacked.
- Cắm USB, mở Diagnostics và thử sáu phím trong Test Mode. Bật chuyển profile tự động và nhấn **Lưu thay đổi** khi sửa cấu hình. Tắt Test Mode khi đã xác nhận đúng phím.

Windows có thể hiển thị cảnh báo vì EXE chưa được ký Authenticode. Chỉ sử dụng bản từ nguồn tin cậy; không tắt cơ chế bảo vệ hệ thống.

## Tính năng

- Sáu phím với profile tự động cho ChatGPT, Tinkercad, YouTube, Fusion 360, Arduino IDE, VS Code và các ứng dụng khác.
- Nhấn đơn, giữ, nhấn đúp, lặp và chuỗi macro.
- Giao diện Studio cục bộ, Light/Dark, sửa cấu hình và Import/Export JSON.
- System Tray, tùy chọn tự khởi động, kết nối lại USB và Test Mode.
- Hoạt động cục bộ, không tài khoản, không cloud, không telemetry.

SW1 cố định: giữ 2 giây để đóng tab/cửa sổ. Khi Desktop thực sự trống, ứng dụng yêu cầu xác nhận trước khi tắt máy. Test Mode chặn thao tác thật.

## Phần cứng

| Tín hiệu | GPIO |
|---|---|
| ROW1 | 5 |
| ROW2 | 6 |
| COL1 | 0 |
| COL2 | 1 |
| COL3 | 2 |

Ma trận 2×3, diode cathode hướng về cột. Giữ các phím được nhả khi cấp nguồn vì GPIO2 là chân strapping. Arduino ESP32 Core 2.0.17, ESP32C3 Dev Module, USB CDC On Boot Enabled.

## Dành cho phát triển

- [Hướng dẫn chi tiết](docs/INSTALLATION.md)
- [Kiến trúc và giao thức MPS2](docs/ARCHITECTURE.md)
- [Profile và phím tắt](docs/PROFILES.md)
- [Báo cáo kiểm thử](TEST_REPORT.md)
- [Mã nguồn bộ cài](personal-setup/BUILD.md)

Firmware ở `firmware/MacroPad_USB`. Backend Go trong `desktop`, frontend trong `web`, tiện ích MV3 trong `browser-extension`. `personal-setup` là mã nguồn bộ cài người dùng. Cấu hình thật được lưu trong thư mục người dùng Windows và không nằm trong repository.

Bản cài đặt được triển khai qua GitHub Releases. Giao diện Studio chạy tại loopback trên Windows và cần backend cục bộ; GitHub Pages không cần thiết để sử dụng thiết bị.

## Trạng thái

Core V2.0 đã được biên dịch, kiểm thử logic, mô phỏng firmware và web/API. Chủ dự án đã báo nhận diện website và chức năng cơ bản hoạt động trên máy cá nhân. Bộ cài gọn đã build và kiểm tra tính toàn vẹn, chưa có thử nghiệm Windows độc lập. Không thử shutdown thật trong môi trường kiểm thử.
