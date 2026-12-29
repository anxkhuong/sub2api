# VietQR với Worker Timo

## Cấu hình

1. Chạy bản backend mới để áp dụng các migration 261–263. Cập nhật tất cả tiến trình backend trước khi mở lại nạp tiền.
2. Đặt các biến môi trường cho tiến trình Sub2API. Với Docker Compose, đặt chúng trong `deploy/.env` dùng khi khởi chạy container.

   | Biến môi trường | Giá trị |
   | --- | --- |
   | `BANK_WEBHOOK_SITE_ID` | ID của website trong `sites.js` |
   | `BANK_WEBHOOK_ORDER_PREFIX` | Tiền tố hai chữ cái in hoa, riêng cho website |
   | `BANK_WEBHOOK_PUBLIC_KEY` | Khóa công khai Ed25519 dạng DER SPKI mã hóa base64 từ cấu hình Worker |
   | `BANK_VIETQR_BENEFICIARY_BIN` | BIN sáu chữ số của tài khoản nhận tiền được Worker theo dõi |
   | `BANK_VIETQR_BENEFICIARY_ACCOUNT` | Số tài khoản nhận tiền đó, giữ nguyên các số 0 ở đầu |

3. Bật tính năng TOTP và thiết lập xác thực hai bước cho tài khoản quản trị. Trong **Quản trị → Cài đặt → Thanh toán**, bật thanh toán, chọn VietQR rồi lưu. Thêm nhà cung cấp với BIN và số tài khoản khớp cấu hình triển khai, cùng tỷ giá VND/USD. Tạo, bật lại, đổi cấu hình hoặc xóa nhà cung cấp VietQR yêu cầu phiên quản trị đã xác thực TOTP. Khi bỏ chọn VietQR và lưu, máy chủ dừng tạo đơn mới và tiếp tục nhận webhook cho đơn cũ. Nếu dùng nhiều cấu hình VietQR đang bật, chúng phải dùng cùng tỷ giá.
4. Thêm mục tương ứng vào `sites.js` của Worker và triển khai Worker. Ví dụ, nếu ID và tiền tố đã đăng ký là `shop2` và `SB`:

   ```js
   { id: "shop2", prefix: "SB", webhook: "https://shop2.example.com/api/payments/bank/webhook" }
   ```

## Đối soát

- Giá gói và số tiền nhập để nạp được quy đổi theo tỷ giá VietQR. Máy chủ làm tròn sang VND nguyên rồi cộng phí thanh toán nếu có. QR chứa số VND và nội dung chuyển khoản của đơn.
- Backend xác minh chữ ký Ed25519 trên `<timestamp>.<site id>.<body thô>` và kiểm tra cửa sổ 300 giây. Khóa riêng chỉ nằm trong Worker. Worker cần ký lại với timestamp mới cho mỗi lần gửi lại sau khi chữ ký hết hạn.
- Giao dịch tiền vào có `balanceOk: true`, đúng mã và đúng số tiền được ghép với đơn. ID giao dịch là khóa duy nhất. Mỗi giao dịch chỉ ghép được với một đơn, kể cả khi Worker gửi lại. Server lưu giao dịch và trạng thái thanh toán trong cùng một giao dịch cơ sở dữ liệu trước khi ghi có hoặc cấp gói.
- Khoản chuyển đúng hạn có thể tự đối soát khi webhook tới muộn. Khoản chuyển sau hạn, chuyển vào đơn đã hủy hoặc vượt hạn mức được giữ để duyệt. Hạn mức ngày tính theo UTC. Đơn chờ còn hạn giữ trước hạn mức. Hạn mức người dùng tính theo số dư sẽ cộng (USD) hoặc giá gói trước quy đổi, còn hạn mức nhà cung cấp VietQR tính bằng VND.
- Đơn đã nhận tiền được tự động thử lại khi quá thời gian xử lý hoặc gặp lỗi tạm thời. Trong lúc đó, màn hình kết quả hướng dẫn người dùng theo dõi đơn hiện có. Một mã ghi có thanh toán chỉ dùng để ghi nhận lịch sử của chủ đơn.
- Khi đối soát đơn cũ, kiểm tra nhật ký đơn nếu có lỗi người nhận của mã ghi có không khớp với chủ đơn. Hệ thống giữ đơn để quản trị viên xác minh thay vì tự ghi có lần nữa.
- Mở **Quản trị → Đơn hàng → Đối soát chuyển khoản VietQR** để xem các giao dịch cần duyệt. Sau khi kiểm tra sao kê, quản trị viên xác thực TOTP và nhập lý do khi ghép giao dịch hoặc đóng phiếu. Hệ thống lưu mã gốc, đơn đích, người duyệt, thời gian và lý do. Giao dịch sai số tiền cần xử lý riêng từ sao kê ngân hàng.
- Kiểm tra một khoản chuyển nhỏ bằng ứng dụng ngân hàng thật trước khi mở VietQR cho khách. Đối chiếu người nhận, số tiền, mã đơn, trạng thái trong lịch sử và số dư hoặc gói đã được cấp.

## Trang công khai

Trang chủ mở rộng hiển thị ở chế độ mặc định. Cài đặt **Nội dung trang chủ** và **Trang chủ thu gọn** vẫn được ưu tiên khi bật. Mục **Thông tin liên hệ** cung cấp email, URL hoặc nội dung hiển thị ở `/contact`.

Các trang `/terms`, `/privacy` và `/refund-policy` có nội dung mặc định bằng tiếng Việt và tiếng Anh. Để công bố nội dung đã được duyệt cho website, chỉnh tài liệu Markdown trong phần điều khoản đăng nhập với ID lần lượt là `terms`, `privacy` và `refund-policy`. Trang công khai dùng tài liệu có ID tương ứng khi tài liệu có nội dung.
