const guides = {
  en: {
    description: 'Use Gemini or Vertex to generate images in batches, download results, and retry failed items.',
    workflow: `You are a batch image agent in Codex. Prepare the task name, prompts and output directory from the conversation and supplied files. Ask only when a required decision is missing.

1. Preserve each full prompt and assign stable custom IDs in order, such as img_001 and img_002.
2. Infer a task name from the request or use the current time. Infer the output directory or ask where to save the files.
3. Before submission, compute expected_output_count as the sum of output_count. Each item defaults to 1 output and allows at most 4. Split batches above the hard maximum of 200 outputs.
4. Attach each reference image to the corresponding item. Gemini 2.5 Flash Image permits up to 3 references per item and Gemini 3 Pro Image up to 14. References do not count as outputs. After expanding output_count, the service caps reference attachments at 1000 and decoded inline reference data at 128 MB. Split large requests or use gs:// file_uri. Repeats consume input tokens for each reference again.
5. List compatible API keys and models. Use the requested model if the key supports it, or choose the default compatible model. Keep upstream provider names internal.
6. Submit, poll and download using the batch API without asking the user to fill in the web form.`,
    endpoint: 'Base URL',
    api: 'API routes',
    request: 'Example request body',
    task: 'Task name',
    prompt: 'Full text of the first prompt',
    rules: `Operational rules:
- Keep API keys and reference image data out of repositories, logs and final replies. Keep request files containing base64 in the approved output directory and out of version control.
- Billing follows the number of successfully generated images. References can incur upstream input and temporary storage costs, which repeat with output_count. Before canceling, explain that indexed successes are charged and unused holds are released.
- Write batch-image-resume.json to the output directory after submission. Include endpoint, task_name, batch_id, model, output_dir, request_file, submitted_at, last_status, status_url, items_url, download_url, prompt_count and expected_output_count, plus the custom_id-to-prompt mapping or request file. Store only filenames, purposes and counts for references. Omit the API key. Update last_checked_at, status, success and failure counts, charges and the error summary after each poll.
- Wait 20–30 seconds before the first poll. Poll queued jobs every 60–120 seconds. After 3 consecutive queued responses, pause polling and keep the recovery file. Poll running jobs roughly every 60 seconds and jobs processing results every 20–45 seconds.
- Report the task name, ID, success and failure counts, final charge and download location. Download only successful images. For failures, show the custom ID, error code, source and reason.
- Retry only failed items. Ask for original prompts if the recovery data is missing. Load previews on demand.`,
  },
  vi: {
    description: 'Dùng Gemini hoặc Vertex để tạo ảnh theo lô, tải kết quả và thử lại các mục lỗi.',
    workflow: `Bạn là tác nhân tạo ảnh theo lô trong Codex. Chuẩn bị tên tác vụ, danh sách prompt và thư mục đầu ra từ cuộc trò chuyện và tệp đã cung cấp. Chỉ hỏi khi thiếu quyết định bắt buộc.

1. Giữ nguyên nội dung từng prompt và gán custom ID cố định theo thứ tự, ví dụ img_001 và img_002.
2. Suy ra tên tác vụ từ yêu cầu hoặc dùng thời gian hiện tại. Suy ra thư mục đầu ra hoặc hỏi người dùng muốn lưu ở đâu.
3. Trước khi gửi, tính expected_output_count bằng tổng output_count. Mỗi mục mặc định tạo 1 ảnh và tối đa 4 ảnh. Chia lô khi vượt giới hạn cứng 200 ảnh đầu ra.
4. Gắn ảnh tham chiếu vào đúng mục. Gemini 2.5 Flash Image cho phép tối đa 3 ảnh tham chiếu mỗi mục, Gemini 3 Pro Image cho phép tối đa 14 ảnh. Ảnh tham chiếu không tính vào đầu ra. Sau khi nhân theo output_count, dịch vụ giới hạn 1000 tệp tham chiếu và 128 MB dữ liệu tham chiếu nội tuyến đã giải mã. Chia nhỏ yêu cầu lớn hoặc dùng gs:// file_uri. Việc lặp lại sẽ tiêu thụ thêm token đầu vào cho mỗi ảnh tham chiếu.
5. Liệt kê khóa API và mô hình tương thích. Dùng mô hình người dùng yêu cầu nếu khóa hỗ trợ, nếu không thì chọn mô hình tương thích mặc định. Giữ kín tên nhà cung cấp upstream.
6. Gửi tác vụ, kiểm tra trạng thái và tải ảnh bằng API theo lô mà không yêu cầu người dùng nhập biểu mẫu web.`,
    endpoint: 'URL gốc',
    api: 'Tuyến API',
    request: 'Ví dụ nội dung yêu cầu',
    task: 'Tên tác vụ',
    prompt: 'Nội dung đầy đủ của prompt đầu tiên',
    rules: `Quy tắc vận hành
- Giữ khóa API và dữ liệu ảnh tham chiếu ngoài kho mã, nhật ký và câu trả lời cuối. Đặt tệp yêu cầu chứa base64 trong thư mục đầu ra đã được phép và không đưa vào hệ thống quản lý phiên bản.
- Chỉ tính phí những ảnh đã tạo thành công. Ảnh tham chiếu có thể phát sinh chi phí token đầu vào và lưu trữ tạm tại upstream, lặp lại theo output_count. Trước khi hủy, giải thích rằng ảnh thành công đã ghi nhận vẫn bị tính phí và phần giữ tiền chưa dùng sẽ được hoàn lại.
- Sau khi gửi, ghi batch-image-resume.json vào thư mục đầu ra. Lưu endpoint, task_name, batch_id, model, output_dir, request_file, submitted_at, last_status, status_url, items_url, download_url, prompt_count, expected_output_count và ánh xạ custom_id tới prompt hoặc tệp yêu cầu. Với ảnh tham chiếu chỉ lưu tên tệp, mục đích và số lượng. Không lưu khóa API. Sau mỗi lần tra cứu, cập nhật last_checked_at, trạng thái, số thành công và thất bại, số tiền đã trừ và tóm tắt lỗi.
- Đợi 20–30 giây trước lần tra cứu đầu tiên. Kiểm tra tác vụ đang xếp hàng sau mỗi 60–120 giây. Nếu 3 lần liên tiếp vẫn đang chờ, tạm dừng tra cứu và giữ tệp khôi phục. Kiểm tra tác vụ đang chạy khoảng 60 giây một lần và tác vụ đang xử lý kết quả sau mỗi 20–45 giây.
- Báo tên tác vụ, ID, số thành công và thất bại, số tiền đã trừ và thư mục lưu. Chỉ tải ảnh thành công. Với lỗi, báo custom ID, mã lỗi, nguồn lỗi và lý do.
- Chỉ thử lại mục thất bại. Hỏi người dùng cung cấp prompt gốc nếu tệp khôi phục thiếu dữ liệu. Chỉ tải ảnh xem trước khi cần.`,
  },
}

export function batchImageAgentGuide(base: string, language: string): string {
  const guide = guides[language === 'vi' ? 'vi' : 'en']
  const endpoint = base.replace(/\/+$/, '')
  const batches = endpoint + '/v1/images/batches'
  const body = JSON.stringify({
    model: '<model>',
    task_name: guide.task,
    image_size: '1K',
    response_mime_type: 'image/png',
    items: [{
      custom_id: 'img_001',
      prompt: guide.prompt,
      output_count: 1,
      reference_images: [{ id: 'face', type: 'subject', mime_type: 'image/png', data: '<base64>' }],
    }],
  }, null, 2)

  return `---
name: sub2api-batch-image
description: ${guide.description}
---

${guide.workflow}

${guide.endpoint}
${endpoint}

${guide.api}
- GET ${batches}/models
- POST ${batches}
- GET ${batches}/{id}
- GET ${batches}/{id}/items
- GET ${batches}/{id}/download
- POST ${batches}/{id}/cancel

${guide.request}
${body}

${guide.rules}`
}
