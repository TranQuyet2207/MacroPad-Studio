# Báo cáo kiểm thử MacroPad Studio 2.0

Ngày 27/12/2026 · môi trường Linux x86-64. Đây là bản cá nhân đã build, chưa nghiệm thu trên máy Windows và phần cứng thật. Không gọi thao tác shutdown, không gửi WM_CLOSE hoặc mô phỏng phím thật vào hệ điều hành đích.

## Đã thực hiện

| Loại | Kết quả quan sát |
|---|---|
| Biên dịch ESP32-C3 | Arduino CLI 1.2.2, Core 2.0.17, FQBN `esp32:esp32:esp32c3:CDCOnBoot=cdc`. Sketch dùng 242.194 / 1.310.720 byte, biến toàn cục 14.060 / 327.680 byte. Build lại và so sánh ba BIN ứng dụng, bootloader, partitions cho kết quả trùng. |
| Mô phỏng firmware | g++ C++11 chạy sketch thật với GPIO, đồng hồ và Serial giả. Đạt kiểm tra sáu tọa độ, dội, nhấn ngắn và lặp lại, sáu phím đồng thời, SW1 qua mốc 2 giây đúng một lần, giữ khi kết nối, đổi token, hết phiên, khung lỗi, Hi-Z cuối vòng và tràn millis. |
| Tích hợp giao thức mô phỏng | `tests/trace.cpp` tạo bản ghi từ sketch. So byte với `tests/mps2.txt` rồi đưa qua bộ phân tích Go và gesture engine. Thu đúng một Ctrl+V và một yêu cầu SW1 ở dạng dữ liệu. Không chạy hành động hệ thống. |
| Kiểm thử Go | 9/9 hàm test cấp gốc đạt với race detector trên Linux. go vet cho Linux và Windows amd64 hoàn tất. Không kết luận tất cả đường chạy đều không có race. |
| Windows x64 | Go 1.25.5, CGO tắt, build PE32+ GUI x86-64 có resource icon. Biên dịch cả test Win64. Chưa chạy EXE hoặc test ABI trên Windows. |
| Web và API | Chromium Headless 141 qua Playwright, kết nối trực tiếp tiến trình Go Linux dùng thư mục tạm. Đạt tạo, đổi tên, nhân bản, xóa, chọn phím, khóa, ghi tổ hợp, cấu hình giữ và đúp, chuỗi, sắp xếp, lặp, undo/redo, theme, tìm kiếm, drag-drop, lưu, reload, xuất/nhập JSON toàn bộ và từng profile, restore, pause, reconnect và Test Action an toàn. |
| Giao diện | Kiểm tra 5 trang không tràn ngang ở chiều rộng 390, 800, 1.024 và 1.380 px. Đã xem trang Device trên Chromium. Kiểm tra riêng highlight SW5 bằng cách thay thế phản hồi trạng thái có chủ đích, sau đó bỏ thay thế và xác nhận hết highlight. Đây là mô phỏng UI. |
| Native Messaging | Chạy tiến trình con Go Linux với đúng origin, gửi JSON qua ống stdin có prefix độ dài, nhận ACK từ host qua stdout, xác nhận Diagnostics báo kết nối rồi mất kết nối khi hết heartbeat. |
| Extension | Node thực thi worker thật với API Chrome giả lập cho hai user agent. Đạt kiểm tra ID từ manifest, đổi tab, điều hướng, focus cửa sổ, loại bỏ query và fragment, từ chối incognito và reconnect. |

Chín nhóm Go gồm TestSwitch, TestSW1Policy, TestProtocol, TestGestures, TestValidation, TestStorageAndSafety, TestHTTPIsolation, TestReconnectGuards và TestFirmwareToHost. Đã kiểm tra chuyển ChatGPT → Tinkercad → Fusion, đổi HWND, domain giả hậu tố, URL ưu tiên, app, khóa thủ công, mất extension, profile bị xóa, Desktop bị chặn, dữ liệu sai phiên, thiếu sequence, chống lặp SW1, chống ghi đè revision cũ, sao lưu và từ chối Host, Origin hoặc token sai.

## Chưa xác minh và giới hạn

- **Chưa thử USB thật**. Chưa xác minh điện áp, diode, GPIO2 lúc boot, CDC enumeration, COM bận, reset, mất nguồn, rút cáp và lỗi semaphore timeout trên driver thật. Timeout và reconnect là cơ chế đã triển khai, chưa có số liệu độ ổn định thực tế.
- **Chưa chạy Windows**. Chưa thử cài/gỡ, registry, Start Menu, auto-start, tray, hiển thị menu, chống nhiều instance khi chạy thật, SendInput, quyền UAC, chuyển desktop ảo, hộp thoại lưu thật và các macro media, file, app, system trên máy đích. EXE chưa có chữ ký Authenticode.
- **Chưa chạy toàn chuỗi Chrome/Edge trên Windows**. Thử Chrome for Testing đầy đủ trên Linux bị chặn khi tạo socket cho tiến trình trình duyệt. Script `tests/chrome.py` được giữ để tái kiểm tra trên Linux hỗ trợ socket. Kiểm thử Chromium headless của website và kiểm thử worker riêng không thay cho Load unpacked thực tế.
- Không có thử nghiệm tắt máy thật. Kết quả kiểm tra SW1 thuộc logic lựa chọn, không xác nhận Windows sẽ tắt. Cửa sổ phụ hoặc cửa sổ hệ thống có thể chặn shutdown dù màn hình trông trống. Cửa sổ Chrome dạng app và popup có thể dùng cùng class với cửa sổ có tab.
- Không cam kết mọi nút đã hoạt động trên Windows. Đặc biệt, đổi startup, thoát Test Mode và hành động thật bị vô hiệu trong bản chạy Linux. Chưa thử mọi shortcut trong ứng dụng đích. Xem `docs/PROFILES.md`.
- Khi mất extension, độ trễ phát hiện tối đa danh định khoảng 1,5 giây cộng chu kỳ kiểm tra. Nếu nhiều hồ sơ cùng báo cáo một trình duyệt, bản tin có thể ghi đè nhau. Tên exe trùng không phân biệt file cài khác đường dẫn. URL dùng prefix, không xét query và fragment.
- Giữ phím và lặp có độ phân giải theo TICK. Macro dài bị hủy nếu đổi focus. Không ghi log duyệt web, không tự khôi phục bản sao lỗi, không ký hoặc tự cập nhật qua mạng.

## Nghiệm thu đề xuất trên Windows

1. Tắt bản cũ. Nạp V2, cài, kiểm tra Test Mode đang bật. Kiểm tra lần lượt SW1–SW6 và giữ nhiều phím. Không có thao tác hệ thống.
2. Trong Test Mode, rút/cắm lại ít nhất 10 lần, có lượt giữ sẵn SW1. Yêu cầu không phát HOLD từ lần giữ cũ, không cần khởi động lại ứng dụng. Ghi lại COM, driver và log nếu thấy timeout.
3. Exit rồi mở Serial Monitor chiếm COM, khởi động Studio. Yêu cầu UI còn phản hồi, báo bận và kết nối lại sau khi đóng Monitor.
4. Đặt Studio cạnh Chrome/Edge. Lần lượt focus ChatGPT, Tinkercad, trang không có rule, cửa sổ trình duyệt khác và Fusion. Kiểm tra profile thực tế. Tắt extension, kiểm tra fallback, bật lại. Thử trạng thái khóa và xóa profile đang khóa.
5. Kiểm tra Pause/Resume, Reconnect, Exit, bật và tắt startup qua một lần đăng nhập lại. Khởi động phiên thứ hai phải không chiếm COM.
6. Chỉ khi chủ máy muốn thử thao tác thật, dùng dữ liệu nháp và cửa sổ riêng. Kiểm tra Copy/Paste và âm lượng trước. Thử SW1 trên tab trống, tiếp theo trên trình soạn thảo có tính năng hỏi lưu, chọn Hủy. Không thử shutdown. Không dùng tài liệu quan trọng.
7. Xuất cấu hình, gỡ theo README, kiểm tra registry/shortcut đã gỡ và JSON được giữ lại.

## Tái lập

- `scripts/check.sh` cần Linux, Go 1.25.5+, g++, Node 24, Python 3 với Playwright và Chromium. Đặt biến CHROME_BIN nếu dùng đường dẫn riêng. Script chạy mô phỏng, test Go, vet, cross-build, kiểm tra worker và UI. Không flash bo.
- `scripts/Build.cmd` trên Windows chạy test và build EXE offline. Không có test nào gọi shutdown. `scripts/Firmware.cmd` cần Arduino CLI đã cài Core 2.0.17.
- `tests/chrome.py` là thử nghiệm bổ sung cần CHROME_FULL trỏ đến Chrome hỗ trợ extension. Dùng hồ sơ tạm và URL giả lập. Không chạy trong check.sh.
- Kết quả thô rút gọn nằm trong `docs/test-output.txt`. Hash cho các file thực thi và firmware nằm trong `SHA256SUMS.txt`.

