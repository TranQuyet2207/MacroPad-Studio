# Changelog

## 2.0 · 27/12/2026 · Bản cá nhân

- Đã đọc sketch USB 1.1, script PowerShell, launcher, README và mô phỏng Arduino đi kèm. Đã đối chiếu thêm sketch BLE cũ. Phần BLE và lưu mapping trên bo không dùng trong V2.
- Kế thừa scan từng cột, Hi-Z, debounce 25 ms, chu kỳ nghỉ 2 ms, HELLO, token 32 ký tự, hết hạn 3,5 giây, chống giữ phím lúc kết nối và giới hạn bộ đệm nhận.
- Sửa COL từ 3–1–0 của source cũ thành **0–1–2** theo sơ đồ đã chốt. ROW giữ nguyên 5–6.
- Đổi giao thức một sự kiện KEY thành MPS2 với sequence, DOWN, UP, TICK, HOLD. Firmware và ứng dụng cũ không tương thích chéo. Nâng cấp cả hai phía.
- Thay trình chạy nền PowerShell bằng Go EXE x64 trong phiên đăng nhập. Kèm bộ cài theo tài khoản, tray menu, startup tùy chọn, Studio cục bộ, extension MV3 và chín profile.
- SW1 phân biệt tab, cửa sổ và Desktop. Có xác nhận trước khi tắt máy. Cài mới vào Test Mode.
- Giới hạn, mức độ kiểm thử và cách tái lập được ghi tại `TEST_REPORT.md`.

