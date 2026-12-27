export default {
  "title": "Khóa truy cập quản trị",
  "authorizationHint": "Chọn những thao tác được phép trong từng phạm vi tài nguyên. Hệ thống từ chối mọi thao tác chưa được cấp quyền.",
  "sharedAccountWarning": "Thay đổi tài khoản dùng chung ảnh hưởng đến tất cả nhóm liên kết. Quyền toàn hệ thống áp dụng độc lập với phạm vi nhóm.",
  "secretWarning": "Khóa đầy đủ chỉ hiển thị một lần. Hãy sao chép và lưu trước khi đóng.",
  "copySecret": "Sao chép khóa",
  "dismissSecret": "Đã lưu, đóng",
  "create": "Tạo khóa quản trị",
  "refresh": "Làm mới",
  "loading": "Đang tải khóa và quyền…",
  "noDescription": "Không mô tả",
  "never": "Không bao giờ",
  "neverUsed": "Chưa bao giờ dùng",
  "summaryLabel": "Tóm tắt phân quyền",
  "editPermissions": "Chỉnh sửa quyền",
  "disable": "Tắt",
  "enable": "Bật",
  "rotate": "Thay khóa",
  "revoke": "Thu hồi vĩnh viễn",
  "deleteRecord": "Xóa bản ghi",
  "editTitle": "Chỉnh sửa khóa",
  "createTitle": "Tạo khóa",
  "name": "Tên",
  "description": "Mô tả",
  "expiration": "Hết hạn lúc (giờ địa phương). Để trống nếu khóa không hết hạn.",
  "allowedIps": "IP hoặc CIDR được phép, mỗi mục một dòng. Để trống để cho phép mọi IP.",
  "enabled": "Bật khóa",
  "allGroups": "Tất cả nhóm, kể cả nhóm được tạo sau này",
  "groups": "Nhóm (chọn nhiều)",
  "includeUngrouped": "Bao gồm tài khoản chưa có nhóm",
  "accountTypes": "Loại tài khoản (chỉ dành cho thao tác tài khoản). Bỏ trống nếu khóa không được truy cập tài khoản.",
  "platforms": "Nền tảng (chọn nhiều). Để trống để cho phép mọi nền tảng.",
  "accountOperations": "Thao tác tài khoản được phép",
  "groupOperations": "Thao tác nhóm được phép (theo nhóm và nền tảng đã chọn ở trên)",
  "modelAllowlistHint": "Danh sách cho phép giới hạn những mô hình mà nhóm có thể gọi.",
  "removeRule": "Bỏ quy tắc",
  "addRule": "Thêm quy tắc tài nguyên",
  "globalPermissions": "Quyền toàn hệ thống (mặc định tắt tất cả)",
  "processing": "Đang xử lý…",
  "save": "Lưu khóa",
  "cancel": "Hủy",
  "other": "Khác",
  "allGroupsSummary": "Mọi nhóm, bao gồm các nhóm trong tương lai",
  "noGroups": "Không có nhóm",
  "ungroupedSummary": ", bao gồm các tài khoản chưa nhóm",
  "noAccountTypes": "Chưa chọn kiểu tài khoản (không có quyền truy cập tài khoản)",
  "anyPlatform": "Bất kỳ nền tảng nào",
  "operationFailed": "Thao tác thất bại. Hãy thử lại.",
  "nameRequired": "Nhập tên phím",
  "expirationInvalid": "Hãy nhập thời điểm hết hạn hợp lệ",
  "saved": "Đã lưu khóa",
  "statusUpdated": "Đã cập nhật trạng thái khóa",
  "rotated": "Đã thay khóa",
  "revoked": "Đã thu hồi khóa vĩnh viễn",
  "removed": "Đã xóa khóa khỏi danh sách. Lịch sử thao tác vẫn được lưu.",
  "copied": "Đã sao chép khóa",
  "copyFailed": "Không sao chép được. Hãy sao chép khóa thủ công.",
  "statusRevoked": "Đã thu hồi",
  "statusDisabled": "Đã tắt",
  "statusExpired": "Đã hết hạn",
  "statusEnabled": "Đã bật",
  "summary": "Quyền toàn hệ thống: {globals} · Quy tắc tài nguyên: {rules}",
  "ruleLine": "Quy tắc {index}: {summary}",
  "expires": "Hạn dùng: {value}",
  "lastUsed": "Dùng lần cuối: {value}",
  "ruleLegend": "Nguyên tắc tài khoản và tài nguyên nhóm {index}",
  "groupFallback": "Nhóm #{id}",
  "ruleSummary": "{groups}; Kiểu tài khoản: {types} (chỉ có tính toán); Nền tảng: {platforms}; thao tác: {count}",
  "rotateConfirm": "Thay khóa “{name}” khiến khóa hiện tại mất hiệu lực ngay. Bạn có muốn tiếp tục?",
  "revokeConfirm": "Thu hồi vĩnh viễn khóa “{name}”. Thao tác này không thể hoàn tác. Bạn có muốn tiếp tục?",
  "deleteConfirm": "Xóa bản ghi khóa “{name}” khỏi danh sách? Lịch sử thao tác vẫn được lưu.",
  "legacy": "Khóa toàn quyền kiểu cũ (có thể chuyển sang khóa theo phạm vi)",
  "fullAccessLabel": "Toàn quyền truy cập (tương thích với khóa quản trị kiểu cũ)",
  "fullAccessWarning": "Khóa này truy cập được mọi tài nguyên quản trị, đọc dữ liệu nhạy cảm và thay đổi tài khoản hoặc cài đặt tài chính, kể cả qua API quản trị được bổ sung sau này. Quy tắc nhóm, nền tảng, loại tài khoản và thao tác không giới hạn khóa này. Các API yêu cầu phiên quản trị trên trình duyệt hoặc xác thực bổ sung vẫn áp dụng các yêu cầu đó.",
  "rulesSuspended": "Đã tạm dừng quy tắc tài nguyên. Các quy tắc sẽ áp dụng lại khi tắt chế độ toàn quyền. Thời hạn, giới hạn IP, giới hạn tần suất và kiểm toán vẫn có hiệu lực.",
  "fullAccessConfirmTitle": "Xác nhận cấp toàn quyền",
  "fullAccessPhrase": "BẬT TOÀN QUYỀN TRUY CẬP",
  "fullAccessPhraseHint": "Nhập “{phrase}” để xác nhận:",
  "unknownPermission": "Quyền chưa xác định ({id})",
  "permissions": {
    "accounts_didentity_dread": {
      "label": "Đọc thư tài khoản, kế hoạch và thời gian tạo (không có dấu hiệu)",
      "category": "Tài khoản"
    },
    "accounts_dusage_dread": {
      "label": "Đọc và làm tươi tỉnh chỉ tiêu và hình ảnh của tài khoản được ủy quyền",
      "category": "Tài khoản"
    },
    "accounts_dstats_dread": {
      "label": "Đọc số liệu sử dụng tài khoản và chi phí",
      "category": "Tài khoản"
    },
    "openai_dquota_dread": {
      "label": "Đọc chỉ tiêu OpenAI ngược dòng và các thiết lập lại",
      "category": "OpenAI"
    },
    "openai_dquota_dreset": {
      "label": "Dùng thiết lập lại OpenAI để phục hồi chỉ tiêu",
      "category": "OpenAI"
    },
    "claude_dresets_dread": {
      "label": "Đọc các thiết bị Claude còn lại (không bao giờ dùng một)",
      "category": "Claude"
    },
    "openai_dreferrals_dread": {
      "label": "Đọc sách OpenAI giới thiệu về tính cao cả và những lời mời còn lại",
      "category": "OpenAI"
    },
    "openai_dreferrals_dinvite": {
      "label": "Gửi thư mời đến cho OpenAI",
      "category": "OpenAI"
    },
    "accounts_doptions_dwrite": {
      "label": "Ghi danh tính của OpenAuth và các tùy chọn kết nối",
      "category": "Tài khoản"
    },
    "accounts_drate_dwrite": {
      "label": "Đặt số hóa đơn tài khoản",
      "category": "Tài khoản"
    },
    "groups_dlist_dread": {
      "label": "Đọc chi tiết nhóm đã chọn (tên, nền tảng và trạng thái)",
      "category": "Nhóm"
    },
    "groups_dcapacity_dread": {
      "label": "Đọc dung lượng nhóm đã chọn ( nhóm thư mục, bất kể kiểu tài khoản)",
      "category": "Nhóm"
    },
    "openai_dtokens_drefresh": {
      "label": "Tờ hiệu ứng chứng nhận cú pháp được hỗ trợ trong khi gọi điện thoại được cung cấp (trở lại các biểu tượng; ủy nhiệm đã chọn được chấp nhận)",
      "category": "OAuth"
    },
    "accounts_dread": {
      "label": "Đọc các tài khoản (đã đóng)",
      "category": "Tài khoản"
    },
    "accounts_dcreate": {
      "label": "Tạo tài khoản",
      "category": "Tài khoản"
    },
    "accounts_dupdate": {
      "label": "Chỉnh sửa tên tài khoản và ghi chú",
      "category": "Tài khoản"
    },
    "accounts_dcredentials": {
      "label": "Ghi thông tin (không có quyền đọc)",
      "category": "Tài khoản"
    },
    "accounts_dmodels_dwrite": {
      "label": "Chỉnh sửa mô hình mã số tài khoản cho phép danh sách và bản đồ",
      "category": "Tài khoản"
    },
    "accounts_dnetwork": {
      "label": "Thay đổi các điểm kết thúc, ủy quyền và các tùy chọn kết nối",
      "category": "Tài khoản"
    },
    "accounts_dstatus": {
      "label": "Bật, tắt, và bật lên kế hoạch tài khoản",
      "category": "Tài khoản"
    },
    "accounts_dschedule": {
      "label": "Thay đổi sự nhất trí, ưu tiên và hạn chế",
      "category": "Tài khoản"
    },
    "accounts_drefresh": {
      "label": "Cập nhật thông tin OAuth",
      "category": "Tài khoản"
    },
    "accounts_drecover": {
      "label": "Xóa các lỗi tài khoản và tình trạng giới hạn tốc độ",
      "category": "Tài khoản"
    },
    "accounts_ddelete": {
      "label": "Xoá tài khoản (các nhánh chia sẻ nhóm)",
      "category": "Tài khoản"
    },
    "accounts_dgroups": {
      "label": "Thay đổi nhóm có thẩm quyền",
      "category": "Tài khoản"
    },
    "groups_dmodels_dread": {
      "label": "Đọc mô hình cho phép danh sách nhóm đã chọn và ID ứng cử viên",
      "category": "Mô hình nhóm"
    },
    "groups_dmodels_dwrite": {
      "label": "Sửa mô hình cho phép nhóm đã chọn (lợi ích toàn thể nhóm)",
      "category": "Mô hình nhóm"
    },
    "proxies_dread": {
      "label": "Đọc ứng dụng IP ủy nhiệm (có tưởng tượng, không có giấy ủy nhiệm)",
      "category": "Hạt"
    },
    "models_ddefaults_dread": {
      "label": "Đọc mã nhận diện danh sách và bản đồ mặc định",
      "category": "Mô hình"
    },
    "dashboard_dread": {
      "label": "Đọc báo cáo kinh doanh toàn trang web",
      "category": "Báo cáo"
    },
    "users_dread": {
      "label": "Đọc mọi hồ sơ người dùng (bao gồm chi tiết liên lạc)",
      "category": "Người dùng"
    },
    "users_dbalance_dread": {
      "label": "Đọc mọi cân bằng người dùng và lịch sử giao dịch",
      "category": "Tài chính"
    },
    "users_dbalance_dwrite": {
      "label": "Thêm hay trừ đi bất kỳ sự số dư người dùng nào",
      "category": "Tài chính"
    },
    "users_dquotas_dread": {
      "label": "Đọc mọi chỉ tiêu của người dùng",
      "category": "Người dùng"
    },
    "users_dquotas_dwrite": {
      "label": "Thay đổi và đặt lại mọi chỉ tiêu nền tảng người dùng",
      "category": "Người dùng"
    },
    "groups_dread": {
      "label": "Đọc tất cả cấu hình nhóm",
      "category": "Nhóm"
    },
    "usage_dread": {
      "label": "Đọc chi tiết và cách sử dụng toàn diện nơi Mạng",
      "category": "Báo cáo"
    },
    "payment_dread": {
      "label": "Đọc tất cả các lệnh thanh toán và báo cáo",
      "category": "Tài chính"
    },
    "payment_dcancel": {
      "label": "Hủy bỏ lệnh thanh toán",
      "category": "Tài chính"
    },
    "payment_dfulfill": {
      "label": "Thử lại lệnh trả tiền ứng nghiệm",
      "category": "Tài chính"
    },
    "payment_drefund": {
      "label": "Yêu cầu hoàn tiền và xác nhận kết quả hoàn trả",
      "category": "Tài chính"
    },
    "payment_dplans_dread": {
      "label": "Đọc mọi kế hoạch thanh toán",
      "category": "Tài chính"
    },
    "payment_dplans_dwrite": {
      "label": "Tạo, chỉnh sửa và xoá kế hoạch thanh công",
      "category": "Tài chính"
    },
    "subscriptions_dread": {
      "label": "Đọc tất cả các hồ sơ đăng ký",
      "category": "Gói đăng ký"
    },
    "subscriptions_dassign": {
      "label": "Gán dài hạn cho bất kỳ người dùng nào",
      "category": "Gói đăng ký"
    },
    "subscriptions_dextend": {
      "label": "Hạn chế mở rộng",
      "category": "Gói đăng ký"
    },
    "subscriptions_drevoke": {
      "label": "Thu hồi chi phí",
      "category": "Gói đăng ký"
    },
    "subscriptions_drestore": {
      "label": "Phục hồi lại đăng ký",
      "category": "Gói đăng ký"
    },
    "subscriptions_dreset": {
      "label": "Đặt lại chỉ tiêu đăng ký",
      "category": "Gói đăng ký"
    },
    "announcements_dread": {
      "label": "Đọc tất cả các thông báo và đọc biên lai",
      "category": "Nội dung"
    },
    "announcements_dwrite": {
      "label": "Tạo, xuất bản và chỉnh sửa thông báo",
      "category": "Nội dung"
    },
    "announcements_ddelete": {
      "label": "Xoá thông báo",
      "category": "Nội dung"
    },
    "promo_dread": {
      "label": "Đọc các mã và hồ sơ quảng cáo",
      "category": "Tài chính"
    },
    "promo_dwrite": {
      "label": "Tạo và chỉnh sửa các lợi ích của mã quảng cáo",
      "category": "Tài chính"
    },
    "promo_ddelete": {
      "label": "Xóa các mật mã thăng tiến",
      "category": "Tài chính"
    },
    "ops_dread": {
      "label": "Đọc thước đo thao tác toàn bộ nơi Mạng",
      "category": "Giám sát"
    },
    "ops_derrors_dread": {
      "label": "Đọc chi tiết yêu cầu lỗi trên toàn trang Mạng (n nhạy cảm)",
      "category": "Giám sát"
    },
    "ops_derrors_dresolve": {
      "label": "Đánh dấu trạng thái giải quyết lỗi",
      "category": "Giám sát"
    },
    "ops_dalerts_dread": {
      "label": "Đọc các quy tắc và sự kiện cảnh báo toàn trang",
      "category": "Giám sát"
    },
    "ops_dalerts_dwrite": {
      "label": "Thay đổi các quy tắc cảnh giác, địa vị và sự im lặng",
      "category": "Giám sát"
    },
    "system_dread": {
      "label": "Đọc phiên bản hệ thống hiện thời và sẵn sàng",
      "category": "Hệ thống"
    }
  },
  "listSeparator": ", "
}
