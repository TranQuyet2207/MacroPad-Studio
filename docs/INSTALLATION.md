# MacroPad Studio 2.0

Bản cá nhân cho Windows 10/11 x64 và ESP32-C3 Super Mini. EXE có sẵn, chạy trong phiên đăng nhập của bạn. Giao diện được nhúng trong EXE và phục vụ trên máy tính. Không cần tài khoản, Python, Node.js hay kết nối Internet để dùng các chức năng cục bộ. Website bên ngoài đương nhiên cần kết nối mạng nếu chưa có nội dung ngoại tuyến.

**Trạng thái bàn giao** — Đã biên dịch firmware và EXE, kiểm tra logic và tích hợp cục bộ trên Linux. Chưa chạy EXE trên Windows hay nạp lên bo của bạn. Xem `TEST_REPORT.md` trước khi bật điều khiển thật.

## Cài lần đầu

1. Giải nén toàn bộ ZIP. Nếu đang chạy V1.1, dùng `windows\Stop.cmd` và `windows\RemoveStartup.vbs` trong **thư mục cũ**. Tắt Serial Monitor, Arduino Serial Plotter và các ứng dụng giữ COM. Không chạy đồng thời hai bản.
2. Mở `firmware\MacroPad_USB\MacroPad_USB.ino` bằng Arduino IDE. Chọn **ESP32C3 Dev Module**, gói **esp32 by Espressif Systems 2.0.17**, **USB CDC On Boot → Enabled**, chọn đúng cổng và Upload. Thả cả sáu phím trong lúc cấp nguồn và reset, đặc biệt SW3 và SW6 dùng GPIO2 strapping. Đóng Serial Monitor sau khi nạp. Nếu IDE và core đã cài thì có thể nạp ngoại tuyến.
3. Chạy **`Install.cmd`** từ thư mục đã giải nén trong phiên người dùng bình thường. Bộ cài chép EXE, tiện ích và đăng ký Native Messaging theo tài khoản, tạo shortcut Start Menu và mở Studio cùng thư mục tiện ích. File EXE chưa ký số. Hãy kiểm tra nguồn và checksum, không tắt cơ chế bảo vệ của hệ điều hành.
4. Trong **Chrome** mở `chrome://extensions` hoặc trong **Edge** mở `edge://extensions`. Bật Developer mode → Load unpacked → chọn thư mục **`%LOCALAPPDATA%\MacroPadStudio\browser-extension`** mà bộ cài vừa mở. Nếu dùng cả hai trình duyệt, làm một lần trên mỗi trình duyệt. Chọn thư mục có `manifest.json`. ID dự kiến là `lkebhoagcfmnfkghmfmknlcbffablijl`. Không chỉnh trường key trong manifest.
5. Vào **Diagnostics**. Đợi Connected, firmware 2.0 và cổng COM. Lần cài đầu bật **Test Mode**. Nhấn từng phím, kiểm tra thứ tự SW1–SW6 và thử giữ SW1 2 giây. Quan sát DOWN, HOLD và UP. Không có thao tác thật trong chế độ này. Rút USB, giữ SW1 rồi cắm lại, xác nhận không có HOLD trước khi nhả và bấm lại.
6. Vào **Settings** bật tự khởi động nếu muốn. Sau khi kiểm tra đúng phím, tắt Device Test Mode và thử âm lượng, Copy/Paste trên nội dung nháp. Chỉ sử dụng SW1 khi đã hiểu quy tắc dưới đây. Sau khi bật tự khởi động, chỉ cần đăng nhập và cắm USB.

Không cần mở file HTML hay giữ tab Studio. Nhấp đúp icon ở khay hệ thống để mở lại, hoặc nhấp phải để chuyển Auto Profile, Pause, Reconnect, Diagnostics và Exit. Đóng tab không thoát ứng dụng. Khi mở lại ứng dụng, dùng liên kết mới từ khay vì mã phiên đã đổi.

## Quy tắc SW1

Giữ tối thiểu 2 giây sau debounce. Mỗi lần giữ chỉ phát một HOLD. Nếu cửa sổ hoặc tab đổi trong lúc giữ, thao tác có thể bị hủy. Nhả rồi nhấn lại. SW1 luôn độc lập với profile.

| Ngữ cảnh | Thao tác |
|---|---|
| Chrome, Edge với cửa sổ trình duyệt được nhận diện | Ctrl+W. Nếu là tab cuối, trình duyệt có thể đóng toàn bộ cửa sổ. |
| Ứng dụng thông thường | Gửi WM_CLOSE tới cửa sổ. Ứng dụng tự xử lý hộp thoại lưu. |
| Desktop của Explorer, không thấy cửa sổ khác | Hỏi xác nhận, mặc định **Không**. Kiểm tra lần nữa trước khi yêu cầu Windows tắt máy. |
| Đang thu nhỏ ứng dụng, không chắc Desktop, taskbar, hộp thoại chuẩn, Pause hoặc Test Mode | Không yêu cầu shutdown. |

Không có shutdown trong danh mục macro. Không tự động dọn tiến trình. Khi kiểm tra an toàn, luôn giữ Test Mode bật và không xác nhận tắt máy.

## Quy trình cấu hình

- **Device** chọn profile cần chỉnh ở đầu sa bàn. Dòng dưới sa bàn hiển thị profile đang chạy và ứng dụng thực sự có focus. Hai giá trị có thể khác vì chính tab Studio đang có focus. Chọn SW2–SW6, đặt tên, icon và các bước. Nút **Ghi** nhận tổ hợp từ bàn phím. Một số phím hệ thống bị trình duyệt chặn, có thể nhập tay như `Ctrl+Shift+K`.
- **Một lần** thực thi ngay khi DOWN nếu không có giữ hoặc nhấn đúp. Nếu có giữ, nhấn ngắn được phân xử khi nhả. Nếu có nhấn đúp, đợi 260 ms sau lần nhả thứ nhất. Có thể kết hợp giữ và đúp, giữ đủ lâu ở lần thứ hai ưu tiên lệnh giữ. Thêm bước để tạo chuỗi, dùng biểu tượng mũi tên đưa bước lên trên.
- **Lặp khi giữ** chỉ áp dụng cho tăng hoặc giảm âm lượng, phím mũi tên và PageUp/PageDown. Chỉ cấu hình một bước đơn, bỏ các bước giữ và đúp. Ngưỡng giữ từ 250–5.000 ms, chu kỳ từ 80–2.000 ms. Firmware báo mẫu mỗi 60 ms, nên nhịp thực tế được làm tròn lên theo mẫu.
- **Test Action** kiểm tra cú pháp trong Test Mode hoặc khi Pause. Ở chế độ thật, phải xác nhận, chờ 3 giây và giữ nguyên cửa sổ/tab. Chuyển focus sẽ hủy. Không thử thao tác đóng tab khi chưa lưu. Để dùng shortcut trong ứng dụng đích, lưu và bấm phím vật lý khi ứng dụng đó có focus.
- **Profiles** tạo mới từ Default, đổi tên, nhân bản, xóa, chỉnh quy tắc từng dòng. Nhân bản bỏ quy tắc để tránh trùng. Default và Browser Default được bảo vệ. Bấm Khóa profile rồi **Lưu thay đổi**. Muốn tự động trở lại, chọn Bỏ khóa hoặc Settings → Tự động rồi lưu. Menu tray đổi chế độ ngay.
- **Actions** tìm kiếm, chọn phím đích rồi nhấn hành động hoặc kéo vào phím. Việc này thay chuỗi nhấn đơn của phím và bỏ lặp. Hoàn tác hoặc làm lại trước khi lưu nếu cần.
- **Settings** đổi COM, giao diện, khóa profile, nhập/xuất toàn bộ JSON và khôi phục mặc định. Import chỉ đưa vào bản nháp sau khi kiểm tra. Xem lại trước khi lưu. Chế độ Test, Pause và tự khởi động nằm ngoài JSON. Tùy chọn startup và Test có hiệu lực ngay. Các thay đổi profile, theme, COM cần **Lưu thay đổi**.
- **Diagnostics** hiển thị trạng thái USB, extension, sự kiện cuối và nhật ký trong RAM. Chuyển tab sang Studio sẽ làm thay đổi ngữ cảnh. Để quan sát profile tự động, đặt Studio và cửa sổ đích cạnh nhau rồi đưa focus sang cửa sổ đích.

## Khắc phục nhanh

| Hiện tượng | Cách kiểm tra |
|---|---|
| Disconnected, access denied hoặc timeout | Đóng bản cũ và Serial Monitor, kiểm tra cáp dữ liệu, đối chiếu Device Manager → Ports. Nhập đúng COM trong Settings, lưu, chọn Reconnect. Để trống để dò VID 303A. |
| Muốn nạp lại firmware hoặc dùng Serial Monitor trên chính bo MacroPad | Chọn **Exit** từ tray để nhả COM. Pause vẫn giữ cổng. |
| Bấm bị sai vị trí | Đối chiếu sơ đồ 5–6 và 0–1–2. V1.1 dùng thứ tự cột khác. Nạp firmware V2 và dùng đúng EXE cùng gói. |
| Không nhận website | Kiểm tra ID, thư mục cài và Diagnostics. Tải lại tiện ích, đóng/mở lại trình duyệt. Với nhiều hồ sơ trình duyệt, chỉ bật tiện ích trong hồ sơ dùng chính. |
| Không tác động tới ứng dụng | Kiểm tra Test, Pause, focus, profile khóa, hộp thoại và mức quyền của ứng dụng đích. Studio không gửi phím tới màn hình UAC. |
| Lỗi JSON | Thoát ứng dụng, giữ bản lỗi riêng. Sao chép `config.json.bak` thành `config.json` trong thư mục cài, rồi mở lại. Không đưa cấu hình từ nguồn không tin cậy vào máy. |
| Cổng 48326 đã bận | Đóng phiên Studio cũ. Không mở cổng ra LAN. Không chuyển tiếp cổng. |

## Cập nhật, gỡ và build

Trước khi cập nhật, xuất JSON, chọn Exit và đóng Chrome/Edge để Windows nhả EXE native host. Chạy lại `Install.cmd`, tải lại tiện ích. Bộ cài bật lại Test Mode. Khi gỡ, xóa tiện ích ở từng trình duyệt, đóng các trình duyệt, Exit ứng dụng và chạy `Uninstall.cmd`. Gỡ giữ lại cấu hình cá nhân tại `%LOCALAPPDATA%\MacroPadStudio`. Xóa thư mục này thủ công nếu muốn bỏ cả dữ liệu.

Để build lại EXE dùng Go 1.25.5 trở lên trên Windows x64, chạy `scripts\Build.cmd`. Đã kèm dependency `golang.org/x/sys` trong vendor và tài nguyên icon `studio_windows_amd64.syso`. Không cần tải module lúc build. Muốn build firmware với Arduino CLI đã cài core, chạy `scripts\Firmware.cmd`. Khuyến nghị nạp trực tiếp từ sketch. Các tệp BIN trong `firmware/build` được tạo khi biên dịch và là các phân vùng riêng, không phải ảnh flash gộp.

Đọc thêm `docs/ARCHITECTURE.md`, `docs/PROFILES.md`, `TEST_REPORT.md` và `CHANGELOG.md`. Kiểm tra bản EXE bằng PowerShell với `Get-FileHash .\bin\MacroPadStudio.exe -Algorithm SHA256` và đối chiếu `SHA256SUMS.txt`.

