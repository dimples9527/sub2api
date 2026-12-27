import { beforeEach, describe, expect, it, vi } from 'vitest'

const { getMock, putMock, postMock, deleteMock } = vi.hoisted(() => ({
  getMock: vi.fn(),
  putMock: vi.fn(),
  postMock: vi.fn(),
  deleteMock: vi.fn(),
}))

vi.mock('../client', () => ({
  apiClient: {
    get: getMock,
    put: putMock,
    post: postMock,
    delete: deleteMock,
  },
}))

import {
  getSupplierBalanceDepletionGlobalSettings,
  updateSupplierBalanceDepletionGlobalSettings,
  listSupplierBalanceAlertConfigs,
  listSupplierBalanceAlertEvents,
  deleteSupplierBalanceAlertEvent,
  scanSupplierBalanceAlerts,
  updateSupplierBalanceAlertConfig,
} from './supplierBalanceAlert'

describe('supplierBalanceAlert API', () => {
  beforeEach(() => {
    getMock.mockReset()
    putMock.mockReset()
    postMock.mockReset()
    deleteMock.mockReset()
    getMock.mockResolvedValue({ data: { items: [], total: 0, page: 1, page_size: 20 } })
    putMock.mockResolvedValue({ data: { provider_id: 8, threshold: '12.50' } })
    postMock.mockResolvedValue({ data: { checked: 1, triggered: 0 } })
    deleteMock.mockResolvedValue({ data: { event_id: 12 } })
  })

  it('loads all balance alert configs without adding an empty provider filter', async () => {
    await listSupplierBalanceAlertConfigs()

    expect(getMock).toHaveBeenCalledWith('/admin/supplier-management/balance-alert/configs', {
      params: undefined,
    })
  })

  it('updates a provider threshold using a decimal string and cooldown seconds', async () => {
    await updateSupplierBalanceAlertConfig(8, {
      enabled: true,
      threshold: '12.50',
      cooldown_seconds: 3600,
    })

    expect(putMock).toHaveBeenCalledWith(
      '/admin/supplier-management/balance-alert/configs/8',
      { enabled: true, threshold: '12.50', cooldown_seconds: 3600 }
    )
  })

  it('keeps event filters and pagination in the event request', async () => {
    await listSupplierBalanceAlertEvents({
      provider_id: 8,
      event_type: 'balance_low',
      status: 'active',
      page: 2,
      page_size: 10,
    })

    expect(getMock).toHaveBeenCalledWith('/admin/supplier-management/balance-alert/events', {
      params: {
        provider_id: 8,
        event_type: 'balance_low',
        status: 'active',
        page: 2,
        page_size: 10,
      },
    })
  })

  it('starts a manual balance scan without a request body', async () => {
    await scanSupplierBalanceAlerts()

    expect(postMock).toHaveBeenCalledWith('/admin/supplier-management/balance-alert/scan')
  })

  it('deletes a balance alert event by id', async () => {
    await deleteSupplierBalanceAlertEvent(12)

    expect(deleteMock).toHaveBeenCalledWith('/admin/supplier-management/balance-alert/events/12')
  })

  it('reads and updates the global depletion master switch settings', async () => {
    getMock.mockResolvedValueOnce({ data: { enabled: false, window_seconds: 1800, depletion_minutes: 60, min_drop: '1', updated_at: '' } })
    putMock.mockResolvedValueOnce({ data: { enabled: true, window_seconds: 600, depletion_minutes: 10, min_drop: '2', updated_at: '' } })

    const current = await getSupplierBalanceDepletionGlobalSettings()
    expect(getMock).toHaveBeenCalledWith('/admin/supplier-management/balance-alert/depletion-settings')
    expect(current.enabled).toBe(false)

    const saved = await updateSupplierBalanceDepletionGlobalSettings({
      enabled: true, window_seconds: 600, depletion_minutes: 10, min_drop: '2',
    })
    expect(putMock).toHaveBeenCalledWith('/admin/supplier-management/balance-alert/depletion-settings', {
      enabled: true, window_seconds: 600, depletion_minutes: 10, min_drop: '2',
    })
    expect(saved.enabled).toBe(true)
  })
})
