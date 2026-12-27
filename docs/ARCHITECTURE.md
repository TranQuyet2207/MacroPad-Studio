# Kiến trúc và giao thức 2.0

## Ranh giới trách nhiệm

| Thành phần | Trách nhiệm |
|---|---|
| firmware/MacroPad_USB | Quét ma trận, debounce, xác nhận phiên, đo thời gian giữ, truyền sự kiện. Không lưu profile. |
| desktop/device | Windows SetupAPI tìm cổng lớp Ports theo VID 303A, mở độc quyền, đọc ghi với timeout, kiểm tra phiên và số thứ tự. |
| desktop/context | GetForegroundWindow, PID và tên file lấy từ QueryFullProcessImageNameW, class của HWND, tab còn hiệu lực và thứ tự ưu tiên. Không lưu tiêu đề. |
| desktop/profiles và profiles | Schema, kiểm tra rule, phím, đường dẫn, sao lưu và lưu JSON bằng file tạm cùng thư mục. |
| desktop/engine | Phân biệt Down, Up, giữ, đúp, lặp. Mỗi phím có trạng thái riêng. |
| desktop/platform | API Windows, SendInput Unicode, WM_CLOSE, kiểm tra Desktop, menu tray, startup HKCU. |
| desktop/localapi và main.go | Chạy HTTP trên loopback, cấp token, điều phối trạng thái và hàng đợi. Chế độ native host chỉ chuyển tiếp dữ liệu tab đến API riêng. |
| browser-extension | Manifest V3, quyền tabs và nativeMessaging, không content script. |
| web | HTML, CSS, JavaScript module. Mọi yêu cầu backend đi qua web/api.js. |
| setup_windows.go | Cài hoặc gỡ theo người dùng, không yêu cầu Python, Node hoặc daemon ở Session 0. |

## Điện và thời gian

| Phím | Tọa độ | ROW | COL |
|---|---|---|---|
| SW1 | 0,0 | GPIO5 | GPIO0 |
| SW2 | 0,1 | GPIO5 | GPIO1 |
| SW3 | 0,2 | GPIO5 | GPIO2 |
| SW4 | 1,0 | GPIO6 | GPIO0 |
| SW5 | 1,1 | GPIO6 | GPIO1 |
| SW6 | 1,2 | GPIO6 | GPIO2 |

Dòng khi đóng switch đi từ pull-up hàng qua switch, anode và cathode diode tới cột ở LOW. Hàng đọc LOW. Mỗi lần chỉ có một COL là OUTPUT LOW, chờ 100 µs rồi đọc hai ROW. Hai COL khác là INPUT không kéo. Kết thúc mỗi cột trả về INPUT. Sau một vòng có nghỉ 2 ms. Debounce 25 ms từng phím. Hiệu hai số uint32_t bảo toàn khoảng trôi qua khi millis quay về 0. GPIO2 là strapping pin, trạng thái khi cấp nguồn được lấy mẫu trước khi setup chạy.

## USB CDC MPS2

115200, 8N1, mỗi khung ASCII kết thúc LF. Bỏ CR. Phiên mới có token ngẫu nhiên 16 byte mã hóa 32 ký tự hex thường. Windows gửi HELLO mỗi giây, hai đầu hết hạn sau khoảng 3,5 giây. Ví dụ một lần giữ SW1 hợp lệ như sau.

```text
HELLO 0123456789abcdef0123456789abcdef
MPS2 READY 0123456789abcdef0123456789abcdef 2.0 0
KEY 0123456789abcdef0123456789abcdef 1 1 DOWN 0
MPS2 READY 0123456789abcdef0123456789abcdef 2.0 1
KEY 0123456789abcdef0123456789abcdef 2 1 HOLD 2000
KEY 0123456789abcdef0123456789abcdef 3 1 UP 2040
```

READY trả về sequence hiện tại để kiểm tra đồng bộ. Mỗi KEY có token, sequence uint32 tăng theo toàn thiết bị, số phím 1–6, loại sự kiện và thời gian ms từ DOWN đã debounce. UP dùng mốc bắt đầu nhả ổn định. SW1 chỉ gửi HOLD một lần khi đạt ngưỡng. SW2–6 gửi TICK khi còn giữ mỗi 60 ms. TICK là mẫu trạng thái, không phải yêu cầu tự lặp. Không đặt timer ở host để tự suy diễn SW1 từ DOWN.

Khi đổi phiên, phím phải được quan sát ở trạng thái nhả ổn định mới được kích hoạt. Host bỏ token cũ, yêu cầu READY trước KEY, hủy phiên khi sequence bị hụt hoặc trình tự nhấn nhả sai. Phiên không chứng minh danh tính phần cứng trước một thiết bị USB giả mạo chủ động. Chỉ dùng bo tin cậy.

Windows mở bằng CreateFile với share mode 0, DTR bật, RTS tắt, timeout đọc tổng 30 ms và ghi 350 ms. Một goroutine thực hiện toàn bộ I/O COM. Lỗi driver, mất heartbeat hoặc phiên hỏng sẽ đóng handle rồi dò lại. Khoảng nghỉ thường 1,5 giây giữa lượt dò. Đây là biện pháp giới hạn tác động của semaphore timeout. Chưa có bằng chứng đã loại bỏ lỗi driver trên máy thật.

## Ngữ cảnh và chống thao tác cũ

Host kiểm tra foreground định kỳ 30 ms và tại sự kiện. Ưu tiên khóa thủ công, URL prefix dài nhất, domain dài nhất, ứng dụng theo basename .exe, Browser Default rồi Default. Khi Chrome/Edge mất tab hợp lệ, Browser Default thay thế ngay sau khi hết hạn. Quy tắc app cho trình duyệt chỉ dùng khi đang có báo cáo tab hợp lệ. Nhận dạng bằng tên tiến trình phù hợp cho ánh xạ cá nhân, không phải một cơ chế xác minh chữ ký ứng dụng.

Extension hỏi active tab của cửa sổ đang focus theo sự kiện và heartbeat 500 ms. Chỉ gửi browser, ID cửa sổ/tab, origin và tối đa 1.024 ký tự pathname. Bỏ query, fragment và nội dung trang. Không áp profile URL cho tab ẩn danh hoặc giao thức nội bộ. Backend đối chiếu exe và liên kết bản tin với HWND foreground tại thời điểm nhận. Xóa ngữ cảnh khi đổi HWND hoặc sau 1,5 giây thiếu heartbeat. ID cửa sổ Chrome không phải HWND. Khi chuyển rất nhanh, có thể có khoảng trễ trước sự kiện mới. Không dùng profile làm ranh giới bảo mật.

Đổi focus, tab, cấu hình, pause, test, hoặc mất thiết bị làm mất hiệu lực công việc đang chờ. Macro chạy tuần tự, kiểm tra lại trước từng bước, trong delay và khi nhập văn bản. Bỏ công việc chờ quá 300 ms để không phát lại thao tác cũ. Gửi cả press/release trong cùng đợt SendInput và nhả bù khi gửi bị thiếu. Nếu modifier vật lý đang giữ, chặn tổ hợp tổng hợp. Hành động mở cửa sổ có thể hủy các bước sau khi focus đổi.

SW1 chỉ xét shutdown với explorer.exe lớp Progman hoặc WorkerW. EnumWindows coi mọi cửa sổ visible hoặc iconic không thuộc nhóm nền Desktop/taskbar Explorer là lý do chặn, kể cả cửa sổ không đọc được, không tên hoặc bị thu nhỏ. Nếu truy vấn thất bại, không shutdown. Sau xác nhận mặc định No, kiểm tra lại focus và danh sách cửa sổ trước khi chạy chương trình shutdown.exe hệ thống với /s /t 0. Không ép đóng ứng dụng. Cơ chế thận trọng có thể chặn cả khi nhìn bề ngoài Desktop trống.

## Giao tiếp và dữ liệu

Chỉ bind IPv4 127.0.0.1:48326. GET phục vụ tài nguyên tĩnh từ embed. POST yêu cầu application/json, đúng Host, Origin chính xác cho UI và Bearer token 256 bit sinh mới theo tiến trình. Liên kết từ tray đặt token trong fragment, web chuyển vào sessionStorage rồi bỏ fragment. CSP giới hạn tài nguyên cùng origin, chặn iframe và không mở CORS.

| POST | Nội dung |
|---|---|
| /state, /config, /defaults | Trạng thái, cấu hình với revision, cấu hình gốc |
| /validate | Kiểm tra Config, không lưu |
| /save | {Revision, Config}, từ chối ghi đè phiên bản mới hơn |
| /mode, /pause, /startup, /reconnect | Điều khiển cục bộ |
| /test | Danh sách Step. Trong chế độ an toàn chỉ kiểm tra cú pháp |
| /bridge | Chỉ nhận báo cáo tab, token riêng, không nhận Origin từ web |

Trình duyệt khởi động cùng EXE ở nhánh Native Messaging. Đóng gói JSON với độ dài 4 byte little-endian, tối đa 8 KiB mỗi báo cáo. Manifest native host giới hạn đúng extension ID. Hai khóa đăng ký dưới HKCU\Software\Google\Chrome và HKCU\Software\Microsoft\Edge tại NativeMessagingHosts\studio.macropad.bridge. Host con không mở COM. File bridge.token trong thư mục người dùng dành cho host con, không mở quyền điều khiển UI.

Cấu hình và nội dung macro là văn bản rõ trong thư mục người dùng. Không lưu mật khẩu, khóa API hoặc dữ liệu nhạy cảm. Không có telemetry. Nhật ký tối đa 60 dòng trong RAM, không chứa URL hay nội dung macro. Thiết kế bảo vệ khỏi trang web ngoài, không chống chương trình độc hại chạy cùng tài khoản Windows. Nếu sau này tách frontend, cần một cơ chế ghép cặp và cấp quyền mới. Không thay bằng CORS wildcard hay công khai cổng.

## Tham chiếu

- [ESP32-C3 GPIO và strapping pins](https://docs.espressif.com/projects/esp-idf/en/stable/esp32c3/api-reference/peripherals/gpio.html)
- [Chrome Native Messaging](https://developer.chrome.com/docs/extensions/develop/concepts/native-messaging)
- [Edge Native Messaging](https://learn.microsoft.com/en-us/microsoft-edge/extensions-chromium/developer-guide/native-messaging)
- [Windows shutdown](https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/shutdown)
- [Windows SendInput](https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-sendinput)

