export default {
  audit: {
    title: "Bản ghi thử ra",
    description: "Ghi âm các thao tác quản lý máy bay bởi Quản lý và Người dùng. Thông tin quản lý chỉ giữ các ký tự đầu tiên/ cuối cùng và yêu cầu các xác lập được sửa chữa. Mục nhập không thể bị xoá riêng; xoá sạch tất cả đòi hỏi xác thực hai giá trị.",
    clearAll: "Xoá tất cả",
    empty: "Vẫn chưa có nhật ký kiểm toán.",
    loadFailed: "Lỗi nạp bản ghi kiểm tra",
    filters: {
      all: "Tất cả",
      q: "Từ khoá",
      qPlaceholder: "Đường dẫn/ hành động/ diễn viên email",
      actorEmail: "Name",
      action: "Hành động",
      clientIp: "Địa chỉ IP khách",
      method: "Phương pháp",
      authMethod: "Phương pháp thô",
      result: "Kết quả",
      resultSuccess: "Thành công",
      resultFailure: "Thất bại",
      startTime: "Thời gian bắt đầu",
      endTime: "Thời gian kết thúc"
    },
    columns: {
      time: "Thời gian",
      actor: "Ator",
      action: "Hành động",
      method: "Phương pháp",
      result: "Kết quả",
      clientIp: "Địa chỉ IP khách",
      detail: "Chi tiết"
    },
    detail: {
      title: "Chi tiết bản ghi thử",
      actorRole: "Vai trò",
      methodPath: "Phương pháp / Đường dẫn",
      latency: "Độ bão hòa",
      requestId: "ID yêu cầu",
      credential: "Giấy ủy nhiệm (dang)",
      userAgent: "Thông tin người dùng",
      requestBody: "Yêu cầu cơ thể (đã đáp ứng)",
      extra: "Thêm"
    },
    clearConfirm: {
      title: "Xoá mọi bản ghi phát thử",
      message: "Việc này sẽ xoá vĩnh viễn mọi bản ghi kiểm tra và không thể gỡ bỏ. Hành động rõ ràng được ghi lại. Tiếp tục không?",
      totpTitle: "Nhập mã hai chiều",
      totpHint: "Dọn sạch các bản ghi kiểm toán đòi hỏi phải xác thực mới.",
      success: "Đã xoá {count} Bản ghi kiểm tra",
      failed: "Không thể xóa sổ sổ ghi chép"
    }
  }
}
