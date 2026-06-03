# google-profile-open
Bạn có thể đóng gói project Go này thành file .exe rất nhanh như sau.

Theo Makefile, app chạy từ entrypoint main.go, nên lệnh build sẽ trỏ vào thư mục đó.

Tạo thư mục output
PowerShell:
New-Item -ItemType Directory -Force dist | Out-Null

Build ra .exe
PowerShell:
$env:CGO_ENABLED="0"
$env:GOOS="windows"
$env:GOARCH="amd64"
go build -ldflags="-s -w" -o .\dist\google-profile-open.exe .\cmd\app

Chạy file .exe
PowerShell:
.\dist\google-profile-open.exe

Nếu app cần biến môi trường (.env)

Chuẩn bị file .env theo hướng dẫn trong README.md
Hoặc set biến môi trường trước khi chạy .exe
Gợi ý thêm:

Build cho máy Windows 32-bit: đổi GOARCH thành 386
Build cho Linux từ máy Windows: đổi GOOS thành linux và tên output bỏ .exe
