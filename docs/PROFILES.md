# Profile, shortcut và giới hạn

## Cấu hình gốc

Các tổ hợp dưới đây là giá trị đặt sẵn. Chưa kiểm tra trực tiếp trên các ứng dụng của bạn. Tùy phiên bản, thiết lập cá nhân, layout bàn phím và vùng focus, kết quả có thể khác.

| Profile | SW2 | SW3 | SW4 | SW5 | SW6 |
|---|---|---|---|---|---|
| Default, Browser Default | Ctrl+C | Ctrl+V | Mute | Âm lượng hệ thống − | Âm lượng hệ thống + |
| ChatGPT | Mở https://chatgpt.com/ | Ctrl+C | Ctrl+V | Ctrl+K | Enter |
| Tinkercad | Ctrl+D | Ctrl+G | Ctrl+Shift+G | Ctrl+Z | Delete |
| Fusion 360 | S | E | I | Ctrl+Z | Ctrl+S |
| Arduino IDE | Ctrl+R | Ctrl+U | Ctrl+Shift+M | Ctrl+T | Ctrl+S |
| YouTube | Shift+P | K | Shift+N | Down | Up |
| VS Code | Ctrl+F5 | Ctrl+dấu huyền | Ctrl+/ | Shift+Alt+F | Ctrl+S |
| Development | Ctrl+C | Ctrl+V | Ctrl+F | Alt+Left | Ctrl+R |

- ChatGPT mở trang chủ qua trình duyệt mặc định cho New chat. Việc này thường mở tab mới, không can thiệp DOM. Ctrl+K tìm hội thoại. Enter chỉ gửi khi ô soạn có focus và thiết lập cho phép. Copy cần chọn nội dung.
- Tinkercad áp dụng cho 3D Design khi vùng thiết kế có focus. Group và Ungroup phụ thuộc lựa chọn đối tượng. Nếu trình duyệt đang giữ focus, Ctrl+D có thể lưu dấu trang. Đối chiếu bản Tinkercad của bạn trước khi dùng trên dự án thật.
- Fusion dùng **S mở Toolbox** để tìm Create Sketch, không giả định phím tắt trực tiếp cho Sketch. E và I lần lượt gọi Extrude và Measure khi môi trường hỗ trợ. Profile nhận fusion360.exe và fusion.exe, kiểm tra tên thực trong Studio.
- Arduino IDE nhận Arduino IDE.exe và arduino.exe. Các thao tác Verify, Upload, Serial Monitor, Format, Save theo keymap mặc định phổ biến. Kiểm tra File → Advanced → Keyboard Shortcuts trong IDE. Khi nạp chính MacroPad, Exit ứng dụng trước.
- YouTube cần focus trình phát. Shift+P cần playlist. Up/Down có thể cuộn trang nếu video chưa có focus.
- VS Code chạy không debug, cần cấu hình chạy tương ứng. Format cần formatter. Phím terminal là dấu huyền ASCII U+0060. Các phím dấu câu giả định layout US.
- Development được gán cho github.com, sử dụng tổ hợp trình duyệt thông dụng. Có thể thêm MATLAB, Office hoặc Explorer bằng quy tắc app, ví dụ `app:matlab.exe`, `app:winword.exe`, `app:explorer.exe`. Profile Explorer không áp dụng cho Desktop.

## Quy tắc và định dạng

Mỗi dòng là một quy tắc độc lập. Không dùng wildcard. Domain viết thường, khớp tên miền gốc và subdomain đúng ranh giới dấu chấm. URL khớp tiền tố phân biệt hoa thường. Đặt dấu / cuối nếu chỉ muốn khớp thư mục con. Bỏ query và fragment.

```text
app:code.exe
domain:github.com
url:https://github.com/settings/
```

Toàn bộ JSON có Version 2, Profiles, Locked, Port, Theme. Mỗi Profile có ID, Name, Rules và Keys theo đúng thứ tự SW2 tới SW6. File đơn có Version và Profile. Có tối đa 80 profile, 64 rule mỗi profile, 16 bước cho mỗi kiểu nhấn. Kích thước cấu hình lưu tối đa 512 KiB. Binding mẫu dưới đây thực hiện Copy khi nhấn ngắn và Save khi giữ.

```json
{
  "Name": "Copy / Save",
  "Icon": "copy",
  "Tap": [{"Type":"key","Value":"Ctrl+C"}],
  "Long": [{"Type":"key","Value":"Ctrl+S"}],
  "Double": [],
  "HoldMS": 550,
  "RepeatMS": 0
}
```

- Type key nhận Ctrl, Alt, Shift, Win và đúng một phím chính. Hỗ trợ chữ A–Z, số, F1–F24, Enter, Tab, Escape, Space, Delete, mũi tên và một số phím dấu câu. Mỗi tổ hợp được nhấn rồi nhả. Không có trạng thái giữ modifier tùy ý qua nhiều bước. Win+R và Ctrl+Alt+Delete bị chặn.
- Type text dùng Unicode, tối đa 4.096 byte mỗi bước. Một số ứng dụng không nhận kiểu nhập tổng hợp này. Type delay dùng chuỗi số mili giây 1–10.000.
- Type website dùng HTTP hoặc HTTPS, không nhúng thông tin đăng nhập. Type app chỉ mở tệp EXE đường dẫn đầy đủ, không truyền đối số, có xác nhận và chặn một số trình thông dịch lệnh. Type folder yêu cầu thư mục tồn tại. Type file giới hạn txt, md, pdf, docx, xlsx, pptx, png, jpg, jpeg, bmp, mp3, mp4, stl, step và ino. Dùng đường dẫn ổ đĩa cục bộ như `C:\Users\Public\Documents`. Không dùng UNC.
- mute, volUp, volDown, play, next, previous, screenshot, desktop, lock, taskManager và explorer có Value là chuỗi rỗng. Screenshot dùng Win+PrintScreen. Không dùng lệnh shell do JSON cung cấp. Một chuỗi phím hoặc văn bản vẫn có thể làm thay đổi tài liệu hay tác động tới terminal đang có focus. Chỉ nhập cấu hình tin cậy.

## Nguồn đối chiếu

- [OpenAI Help – tìm kiếm hội thoại](https://help.openai.com/en/articles/10056348-finding-your-chats-projects-and-files-in-chatgpt)
- [Tinkercad Getting Started Guide](https://images.tinkercad.com/jl5ii4oqrdmc/4nMtGEJi53o3n7V2KJKG7a/0b1818fdecff4868bebc74ebeaf925cf/Tinkercad_Getting_Started_Guide_printable.pdf)
- [Autodesk Fusion keyboard shortcuts](https://help.autodesk.com/view/fusion360/ENU/?contextId=GS-KEYBOARD-SHORTCUTS)
- [Arduino IDE Serial Monitor](https://docs.arduino.cc/software/ide-v2/tutorials/ide-v2-serial-monitor) và [bảng tổng hợp của bên thứ ba](https://usethekeyboard.com/arduino/)
- [YouTube Help – shortcuts](https://support.google.com/youtube/answer/7631406)
- [VS Code – Windows keybindings](https://code.visualstudio.com/docs/reference/default-keybindings)

