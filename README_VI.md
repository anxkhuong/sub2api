# Sub2API

[English](README.md) | Tiếng Việt

Sub2API là cổng API cho nhiều nhà cung cấp AI. Quản trị viên có thể quản lý khóa API, nhóm, tuyến mô hình, hạn mức và mức sử dụng ở cùng một nơi.

## Ngôn ngữ

Giao diện và mẫu email tích hợp hỗ trợ tiếng Việt và tiếng Anh. Chọn ngôn ngữ ở thanh điều hướng. Lựa chọn được lưu trong trình duyệt. Ở lần truy cập đầu, hệ thống dùng ngôn ngữ được hỗ trợ đầu tiên trong cài đặt trình duyệt, rồi dùng tiếng Anh làm mặc định.

## Triển khai và vận hành

- [Triển khai bằng Docker Compose](deploy/README.md)
- [Bảo vệ cổng HTTP, SSE và WebSocket](deploy/EDGE_SECURITY.md)
- [Tính phí trả trước, nhật ký giao dịch và tích hợp NanoGPT](deploy/PREPAID_BILLING.md)
- [Giấy phép mã nguồn](LICENSE)

Trước khi triển khai, hãy đọc [lưu ý về điều khoản dịch vụ và trách nhiệm vận hành](README.md#-important-notice) và [cam kết tuân thủ dành cho quản trị viên](docs/legal/admin-compliance.en.md). Bên triển khai chịu trách nhiệm đáp ứng các điều khoản của nhà cung cấp và quy định pháp luật áp dụng.
