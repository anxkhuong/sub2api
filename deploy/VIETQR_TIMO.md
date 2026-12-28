# VietQR với Worker Timo

## Cấu hình

1. Chạy bản backend mới để áp dụng migration `261_vietqr_bank_transfers.sql` và `262_payment_fulfillment_recovery.sql`. Cập nhật tất cả tiến trình backend trước khi mở lại nạp tiền.
2. Đặt ba biến môi trường cho tiến trình Sub2API. Với Docker Compose, đặt chúng trong `deploy/.env` dùng khi khởi chạy container.

   | Biến môi trường | Giá trị |
   | --- | --- |
   | `BANK_WEBHOOK_SITE_ID` | ID của website trong `sites.js` |
   | `BANK_WEBHOOK_ORDER_PREFIX` | Tiền tố hai chữ cái in hoa, riêng cho website |
   | `BANK_WEBHOOK_PUBLIC_KEY` | Khóa công khai Ed25519 dạng DER SPKI mã hóa base64 từ cấu hình Worker |

3. Trong **Quản trị → Cài đặt → Thanh toán**, bật thanh toán và chọn VietQR. Thêm nhà cung cấp VietQR với BIN của tài khoản Timo, số tài khoản nhận dùng chung và số VND cho mỗi USD. Dùng mã BIN và số tài khoản đã được Timo xác nhận. Hạn mức cấp nhà cung cấp tính bằng VND. Nếu dùng nhiều cấu hình VietQR đang bật, chúng phải dùng cùng tỷ giá.
4. Thêm mục tương ứng vào `sites.js` của Worker và triển khai Worker. Ví dụ, nếu ID và tiền tố đã đăng ký là `shop2` và `SB`:

   ```js
   { id: "shop2", prefix: "SB", webhook: "https://shop2.example.com/api/payments/bank/webhook" }
   ```

## Đối soát

- Giá gói và số tiền nhập để nạp được quy đổi theo tỷ giá VietQR. Máy chủ làm tròn sang VND nguyên rồi cộng phí thanh toán nếu có. QR chứa số VND và nội dung chuyển khoản của đơn.
- Backend xác minh chữ ký Ed25519 trên `<timestamp>.<site id>.<body thô>` và kiểm tra cửa sổ 300 giây. Khóa riêng chỉ nằm trong Worker. Worker cần ký lại với timestamp mới cho mỗi lần gửi lại sau khi chữ ký hết hạn.
- Giao dịch tiền vào có `balanceOk: true`, đúng mã và đúng số tiền được ghép với đơn. ID giao dịch là khóa duy nhất. Mỗi giao dịch chỉ ghép được với một đơn, kể cả khi Worker gửi lại. Server lưu giao dịch và trạng thái thanh toán trong cùng một giao dịch cơ sở dữ liệu trước khi ghi có hoặc cấp gói.
- Đơn đã nhận tiền được tự động thử lại khi quá thời gian xử lý hoặc gặp lỗi tạm thời. Trong lúc đó, màn hình kết quả hướng dẫn người dùng theo dõi đơn hiện có. Một mã ghi có thanh toán chỉ dùng để ghi nhận lịch sử của chủ đơn.
- Khi đối soát đơn cũ, kiểm tra nhật ký đơn nếu có lỗi người nhận của mã ghi có không khớp với chủ đơn. Hệ thống giữ đơn để quản trị viên xác minh thay vì tự ghi có lần nữa.
- Mở **Quản trị → Đơn hàng → Đối soát chuyển khoản VietQR** để xem tiền ra, mã không khớp, lệch số tiền và lệch số dư. Sau khi kiểm tra sao kê, quản trị viên có thể ghép một giao dịch tiền vào với đơn VietQR đúng số tiền hoặc đóng phiếu đối soát. Giao dịch sai số tiền cần xử lý riêng từ sao kê ngân hàng.
- Kiểm tra một khoản chuyển nhỏ bằng ứng dụng ngân hàng thật trước khi mở VietQR cho khách. Đối chiếu người nhận, số tiền, mã đơn, trạng thái trong lịch sử và số dư hoặc gói đã được cấp.

## Trang công khai

Trang chủ mở rộng hiển thị ở chế độ mặc định. Cài đặt **Nội dung trang chủ** và **Trang chủ thu gọn** vẫn được ưu tiên khi bật. Mục **Thông tin liên hệ** cung cấp email, URL hoặc nội dung hiển thị ở `/contact`.

Các trang `/terms`, `/privacy` và `/refund-policy` có nội dung mặc định bằng tiếng Việt và tiếng Anh. Để công bố nội dung đã được duyệt cho website, chỉnh tài liệu Markdown trong phần điều khoản đăng nhập với ID lần lượt là `terms`, `privacy` và `refund-policy`. Trang công khai dùng tài liệu có ID tương ứng khi tài liệu có nội dung.
