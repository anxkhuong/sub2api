import { describe, expect, it } from 'vitest'

import en from '../locales/en'
import vietnamese from '../locales/vi'

describe('risk control locale copy', () => {
  it('describes worker runtime as audit and pre-block record processing', () => {
    expect(vietnamese.admin.riskControl.workerStatusHint).toContain('ghi nhận trước khi chặn')
    expect(vietnamese.admin.riskControl.workerStatusHint).not.toContain('tác vụ quan sát')
    expect(en.admin.riskControl.workerStatusHint).toContain('pre-block record tasks')
    expect(en.admin.riskControl.workerStatusHint).not.toContain('observation tasks')
  })

  it('keeps pre-block audit key summary aware of async worker load', () => {
    expect(vietnamese.admin.riskControl.preBlockAPIKeyLoadSummary).toContain('Tiến trình xử lý: {workerActive} / {workerTotal}')
    expect(en.admin.riskControl.preBlockAPIKeyLoadSummary).toContain('worker: {workerActive} / {workerTotal}')
  })

  it('does not describe pre-block audit key polling as bypassing the worker pool', () => {
    expect(vietnamese.admin.riskControl.preBlockAPIKeyLoadHint).toBe("Kiểm tra đồng bộ trước khi chặn luân phiên dùng trực tiếp các khóa kiểm toán khả dụng.")
    expect(vietnamese.admin.riskControl.preBlockAPIKeyLoadHint).not.toContain("nhóm tiến trình")
    expect(en.admin.riskControl.preBlockAPIKeyLoadHint).not.toContain('worker pool')
  })
})
