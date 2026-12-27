/** Channel Monitor V2 (user + admin passive monitor UI) */
export default {
  channelMonitorV2: {
    title: "Bộ theo dõi kênh",
    updating: "Đang cập nhật dữ liệu",
    updatedTo: "Cập nhật {time}",
    partialCoverage: "Tin tức lịch sử phần nào",
    bootstrap: {
      title: "Xây dựng dữ liệu theo dõi lịch sử",
      description:
        "Lần đầu tiên, sự kết hợp thụ động tích hợp âm thầm lấp đầy 90m, 24h, 7h, và 30m cửa sổ phía sau.",
      progress: "{percent} Hoàn tất %",
      working: "Phân biệt chủng tộc ở phía sau...",
    },
    timeRange: "Khoảng thời gian",
    clearFilters: "Đặt lại",
    refreshingFilters: "Bộ lọc đã thay đổi; ma trận làm tươi tỉnh, xu hướng và chi tiết...",
    switchingData: "Đang chuyển đổi dữ liệu đã lọc...",
    summaryAria: "Bản tóm tắt phạm vi đã chọn",
    loadFailed: "Lỗi nạp bộ theo dõi kênh",
    detailLoadFailed: "Lỗi tải chi tiết kênh",
    otherModels: "Mô hình khác",
    ignored: "Đã bỏ qua",
    currentUser: "Người dùng hiện thời",
    ranges: { '90m': "90mm", '24h': "24h", '7d': "7d", '30d': "30d" },
    filters: {
      platform: "Nền tảng", allPlatforms: "Tất cả", group: "Nhóm", allGroups: "Tất cả", model: "Mô hình", allModels: "Tất cả",
      empty: "Tuỳ chọn", selectedCount: "{count}", labelValue: "{label}: {value}"
    },
    groupBy: {
      label: "Nhóm theo", platform: "Nền tảng", platformGroup: "Nền tảng / Nhóm", platformModel: "Nền tảng / Mô hình", platformGroupModel: "Nền tảng / Nhóm / Mô hình"
    },
    trendView: { label: "Xem Trend", pulse: "Ma trận Mạch", line: "Biểu đồ Đường" },
    healthMode: { label: "Hiển thị sức khỏe", overall: "Tổng cộng", success: "Lỗi", ttft: "Vật kỷ niệm đầu tiên", cache: "Tốc độ bộ nhớ tạm" },
    tabs: { aria: "Kích thước chi tiết", models: "Mô hình", errors: "Lý do lỗi", users: "Chỉ mục người dùng" },
    metrics: {
      rpm: "RPM",
      tpm: "TPM",
      tps: "Tokens/s",
      rpmDetail: "Yêu cầu mỗi phút",
      tpmDetail: "Sắc trong mỗi phút",
      tpsDetail: "Bị biến dạng như TPM 60",
      errorRate: "Lỗi",
      ttft: "Vật kỷ niệm đầu tiên",
      ttftP50: "P50 hiệu bài đầu tiên",
      durationP50: "Thời lượng P50",
      cacheRate: "Tốc độ bộ nhớ tạm",
      cacheDetail: "Đọc chia sẻ bộ nhớ tạm",
      successRate: "Tỷ lệ thành công",
      successRateValue: "Tỷ lệ thành công {value}",
      errorRateValue: "Lỗi {value}",
      rpmValue: "RPM {value}",
      tpmValue: "TPM {value}",
      tpsValue: "Tokens/s {value}",
      ttftValue: "Vật kỷ niệm đầu tiên {value}",
      durationValue: "Thời gian {value}",
      cacheRateValue: "Tốc độ bộ nhớ tạm {value}",
    },
    table: { platformModel: "Nền tảng / Mô hình", rank: "Rak", user: "Người dùng" },
    empty: { title: "Không có dữ liệu cần hiển thị", description: "Cố gắng thay đổi phạm vi hay bộ lọc thời gian" },
    bucket: { minutes: "{count}- những phút xô", hours: "{count}- giờ đổ xô", days: "{count}- xô hàng ngày" },
    matrix: {
      title: "Xu hướng dễ bị tổn thương", description: "Mỗi hàng là một chiều không gian kênh và mỗi khối là một khoảng tổng hợp; lơ lửng cho chi tiết", wheelZoom: "Cuộn qua khối để phóng to phạm vi (không tên, khối rộng hơn)", wheelZoomX: "Cuộn qua khối để phóng to phạm vi (không tên, khối rộng hơn)", dimension: "Không gian kênh", emptyTitle: "Không có dữ liệu ma trận cho cửa sổ đã chọn", legendAria: "Huyền thoại về sức khỏe", bad: "Tệ", good: "Tốt", healthyLegend: "Khỏe mạnh (TP80)", warningLegend: "Xem (50–79)", criticalLegend: "Nghiêm trọng (<50)", unknownLegend: "Không có đường truyền / mẫu không đủ", noTraffic: "Không có giao thông trong khoảng này", noTrafficAt: "{time} · Không có giao thông", scoreLine: "Điểm mạnh {score}", resetZoom: "Đặt lại phóng đại"
    },
    chart: {
      title: "Xu hướng dễ bị tổn thương", description: "Xu hướng làm mịn: tốc độ lỗi . lần đầu hiệu ứng P50_ 2 bộ nhớ tạm", emptyTitle: "Không có dữ liệu xu hướng cho cửa sổ đã chọn", errorLegend: "Tỷ lệ lỗi (hình trái%)", cacheLegend: "Tốc độ bộ nhớ tạm (ra trái trục %)", ttftLegend: "_P50 hiệu suất đầu tiên (ra phải trục)", errorDataset: "Xu hướng lỗi", cacheDataset: "Xu hướng tỷ lệ bộ nhớ tạm %", ttftDataset: "Xu hướng đầu tiên P50 (ms)", percentAxis: "Tốc độ %", resetZoom: "Đặt lại phóng đại"
    },
    errorDetail: { http: "HTTP {code}", upstream: "Upstream {code}", noMessage: "Không có thông điệp lỗi", empty: "Tỷ lệ phân loại (chỉ có quyền quản trị)" },
    errorCategories: {
      content_policy: "Chính sách nội dung", authentication: "Xác thực", context_limit: "Giới hạn ngữ cảnh", invalid_request: "Yêu cầu sai", model_unsupported: "Mô hình không được hỗ trợ", group_access: "Truy cập nhóm", quota_or_balance: "Qutata hoặc số dư", account_pool_unavailable: "Không có hồ sơ tài khoản", rate_or_capacity: "Tốc độ hay khả năng", timeout: "Hết giờ", transport_or_stream: "Vận chuyển hay lưu", upstream_forbidden: "Lên dòng bị cấm.", not_found: "Không tìm thấy", client_cancelled: "Khách hàng đã hủy bỏ", upstream_5xx: "Ngược dòng 5x", internal: "Nội bộ", other: "Khác"
    },
    rank: {
      gold: "Vàng nhạt",
      silver: "Phát 2 bạc.",
      bronze: "Đồng xanh",
      place: "Rak {n}",
      unranked: "Chưa quay",
    },
    settings: {
      title: "Bộ theo dõi dữ liệu V2",
      description:
        "Cấu hình các kích cỡ tổng hợp thụ động (Platform / model/ group) và làm tươi các kênh. Màu sắc và chi tiết trên trang chủ cho thấy tốc độ, RPM và TPM — chứ không phải âm lượng yêu cầu tuyệt đối.",
      save: "Lưu",
      loading: "Đang nạp...",
      loadFailed: "Lỗi nạp cấu hình V2",
      saveSuccess: "Bộ theo dõi tập tin V2 đã lưu",
      saveFailed: "Lỗi lưu cấu hình V2",
      modeBanner:
        "Chế độ hệ thống hiện thời {mode} . V2 phút tổng hợp sẽ không chạy; cấu hình này có thể được chuẩn bị bây giờ và có tác động sau khi chuyển sang {modeV2} . Thay đổi chế độ theo bộ chuyển đổi tính năng hệ thống",
      modeClosed: "Bộ theo dõi kênh bị tắt",
      modeV1: "Bộ dò hoạt động V1",
      modeV2: "Bộ theo dõi thụ động V2",
      enableTitle: "Bật sự tổng hợp V2",
      enableHint:
        "Ứng dụng khi chế độ hệ thống là V2. Tắt nó chỉ dừng khả năng tổng hợp của cấu hình này; chế độ chuyển đổi hệ thống vẫn còn dưới các công tắc tính năng.",
      refreshTitle: "Khoảng phân cách",
      refreshHint: "Ảnh hưởng đến độ hạt thời gian ma trận và độ bền tươi",
      refreshAria: "Khoảng phân cách",
      selectPlatform: "Chọn một nền tảng",
      addPlatform: "Thêm nền",
      platformsTitle: "Nền tảng và mô hình",
      platformsHint:
        "Để trống = Hiển thị tất cả các tên mẫu thật; khi điền vào, chỉ có những mô hình được liệt kê có hàng riêng và cuộn còn lại vào “Những tên khác",
      modelsPlaceholder: "Trống = tất cả các mô hình thật; hoặc liệt kê các mô hình phổ biến (phần khác)",
      badgeAllModels: "Mọi mô hình",
      badgeOther: "+ Khác",
      groupsTitle: "Nhóm đã theo dõi",
      groupsSelected: "{count} đã chọn",
      groupsAll: "Mọi nhóm",
      groupsEmpty: "Không có nhóm sẵn sàng",
      errorsTitle: "Lỗi phân loại và bỏ qua",
      errorsHint:
        "Đã kiểm tra “các loại vi phạm không rõ danh tính được loại trừ khỏi tỷ lệ sai sót và mức độ sức khỏe, nhưng vẫn có vẻ xám xịt trong lỗi này.",
      ignoredSummary: "Đã bỏ qua {ignored} phân loại · đếm theo tỷ lệ lỗi {counted} phân loại",
      healthTitle: "Ngưỡng sức khỏe",
      healthHint:
        "Kiểm soát các dây màu và điểm chung của người dùng. Mặc định là tỷ lệ lỗi nhỏ hoặc bộ nhớ tạm thấp không hiển thị ngay là không lành mạnh.",
      fields: {
        minimumSample: "Mẫu tối thiểu",
        warningError: "Lỗi xem %s",
        criticalError: "Lỗi đánh giá %",
        targetTtft: "Mục tiêu TTFT",
        warningTtft: "TTFT xem ms",
        criticalTtft: "Ms quan trọng TTFT",
        warningCache: "Đồng hồ chấp nhận tốc độ tạm %",
        criticalCache: "Tỷ lệ bộ nhớ tạm quan trọng %",
      },
      namedModelsEmpty: "Danh sách mẫu nền trống: mọi tên kiểu mẫu thật sẽ được hiển thị (không được gấp lại thành “một tên khác).",
      namedModelsCount: "Hiện {count} Kích thước mô hình được đặt tên; mô hình chưa được liệt kê được gấp thành dạng không thay đổi.",
      userContractTitle: "Hợp đồng hiển thị người dùng",
      userContract: {
        health: "Trọng lượng màu sức khỏe: tỷ lệ lỗi 60% + lần đầu P50 20% + tỷ lệ nhớ tạm 20% (thresholds có thể cấu hình ở trên)",
        trend: "Trend có thể chuyển giữa ma trận xung và biểu đồ dòng (dữ liệu · lưu tạm ·)",
        latency: "Độ lắc lư cho thấy AVG/ P50_ P90; chưa hiển thị số đếm/ lỗi tuyệt đối",
        models: "Danh sách mô hình trống hiển thị tên thật và không bao giờ bỏ hết mọi thứ vào “một danh sách khác",
      },
    },
    admin: {
      descriptionV1:
        "Chế độ hệ thống là bộ thăm dò hoạt động V1: quản lý máy thăm dò và chạy kiểm tra bây giờ; không chạy tổng hợp V2.",
      descriptionV2:
        "Chế độ hệ thống là giám sát thụ động V2: cấu hình kích thước tổng hợp; thăm dò V1 hoạt động không chạy.",
      tabAria: "Quản lý màn hình",
      tabV2: "Bộ theo dõi dữ liệu V2",
      tabV1Active: "Bộ dò hoạt động V1",
      tabV1History: "Lịch sử V1 (không hoạt động trong chế độ hiện thời)",
    },
  },
}
