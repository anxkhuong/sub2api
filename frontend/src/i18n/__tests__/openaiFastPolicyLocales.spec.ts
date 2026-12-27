import { describe, expect, it } from 'vitest'

import en from '../locales/en'
import vietnamese from '../locales/vi'

describe('OpenAI Fast/Flex policy locale keys', () => {
  it('exposes user scope copy at the runtime vietnamese path', () => {
    expect(vietnamese.admin.settings.openaiFastPolicy).toMatchObject({
      userIds: "Người dùng cụ thể",
      userIdsHint: "Hãy gõ bất cứ phần nào của thư điện tử người dùng cần tìm kiếm. Bỏ rỗng để áp dụng cho mọi người dùng Sub2API. Người dùng đã chọn yêu cầu khớp từ các khoá hệ thống của họ và đặt ưu tiên trên các quy tắc toàn cục.",
      userSearchPlaceholder: "Tìm kiếm bằng email người dùng",
      userSearchEmpty: "Không tìm thấy người dùng nào tương ứng",
      userDeleted: "(được xóa)",
      userIdFallback: "Người dùng #{id}",
      removeUser: "Gỡ bỏ người dùng"
    })
  })

  it('exposes user scope copy at the runtime en path', () => {
    expect(en.admin.settings.openaiFastPolicy).toMatchObject({
      userIds: 'Specific users',
      userIdsHint: 'Type any part of a user email to search. Leave empty to apply to all Sub2API users. Selected users match requests from their API keys and take precedence over global rules.',
      userSearchPlaceholder: 'Search by user email',
      userSearchEmpty: 'No matching users found',
      userDeleted: '(deleted)',
      userIdFallback: 'User #{id}',
      removeUser: 'Remove user'
    })
  })

  it('describes target and other-model actions without whitelist terminology', () => {
    expect(vietnamese.admin.settings.openaiFastPolicy).toMatchObject({
      tierAll: "Tất cả mức dịch vụ",
      tierUltrafast: 'ultrafast',
      tierMissing: "Không truyền mức dịch vụ",
      modelWhitelist: "Mô hình đích",
      fallbackAction: "Xử lý các mô hình khác",
      summaryTargetModels: "Mô hình đích",
      summaryOtherModels: "Mô hình khác"
    })
    expect(vietnamese.admin.settings.openaiFastPolicy.modelWhitelistHint).toContain(
      'Để trống để áp dụng Hành động cho tất cả mô hình'
    )
    expect(vietnamese.admin.settings.openaiFastPolicy.modelWhitelistHint).not.toContain('danh sách cho phép')

    expect(en.admin.settings.openaiFastPolicy).toMatchObject({
      tierAll: 'All tier values',
      tierUltrafast: 'ultrafast',
      tierMissing: 'Omitted tier',
      modelWhitelist: 'Target models',
      fallbackAction: 'Other models action',
      summaryTargetModels: 'Target models',
      summaryOtherModels: 'Other models'
    })
    expect(en.admin.settings.openaiFastPolicy.modelWhitelistHint).toContain(
      'Leave empty to apply Action to all models'
    )
    expect(en.admin.settings.openaiFastPolicy.modelWhitelistHint).not.toContain('whitelist')
  })
})
