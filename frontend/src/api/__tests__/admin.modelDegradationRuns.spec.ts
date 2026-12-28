import { beforeEach, describe, expect, it, vi } from 'vitest'
import { apiClient } from '../client'
import modelDegradationAdminAPI from '../admin/modelDegradation'

vi.mock('../client', () => ({
  apiClient: {
    get: vi.fn(),
    post: vi.fn(),
    put: vi.fn(),
    delete: vi.fn(),
  },
}))

const mockedClient = vi.mocked(apiClient)

describe('admin model degradation single run soft delete API', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('按条软删除与恢复检测结果', async () => {
    mockedClient.delete.mockResolvedValueOnce({ data: { deleted: true, id: 42 } })
    mockedClient.post.mockResolvedValueOnce({ data: { restored: true, id: 42 } })

    await modelDegradationAdminAPI.deleteModelDegradationRun(42)
    await modelDegradationAdminAPI.restoreModelDegradationRun(42)

    expect(mockedClient.delete).toHaveBeenCalledWith('/admin/model-degradation/runs/42')
    expect(mockedClient.post).toHaveBeenCalledWith('/admin/model-degradation/runs/42/restore')
  })
})
