import { describe, it, expect, beforeEach } from 'vitest'
import { useUIStore } from './uiStore'

describe('useUIStore', () => {
  beforeEach(() => {
    useUIStore.setState({
      sidebarOpen: true,
      activeTab: 'rules',
      notifications: [],
    })
  })

  it('has default sidebar open', () => {
    const state = useUIStore.getState()
    expect(state.sidebarOpen).toBe(true)
  })

  it('has default active tab rules', () => {
    const state = useUIStore.getState()
    expect(state.activeTab).toBe('rules')
  })

  it('has empty notifications by default', () => {
    const state = useUIStore.getState()
    expect(state.notifications).toEqual([])
  })

  it('setSidebarOpen updates sidebar state', () => {
    const { setSidebarOpen } = useUIStore.getState()
    setSidebarOpen(false)
    expect(useUIStore.getState().sidebarOpen).toBe(false)
    setSidebarOpen(true)
    expect(useUIStore.getState().sidebarOpen).toBe(true)
  })

  it('setActiveTab updates active tab', () => {
    const { setActiveTab } = useUIStore.getState()
    setActiveTab('conflicts')
    expect(useUIStore.getState().activeTab).toBe('conflicts')
    setActiveTab('dag-editor')
    expect(useUIStore.getState().activeTab).toBe('dag-editor')
  })

  it('addNotification adds notification to list', () => {
    const { addNotification } = useUIStore.getState()
    addNotification({ type: 'success', message: '操作成功' })
    expect(useUIStore.getState().notifications.length).toBe(1)
    expect(useUIStore.getState().notifications[0].message).toBe('操作成功')
    expect(useUIStore.getState().notifications[0].type).toBe('success')
  })

  it('addNotification generates ids based on timestamp', () => {
    const { addNotification } = useUIStore.getState()
    addNotification({ type: 'info', message: '消息1' })
    const firstId = useUIStore.getState().notifications[0].id
    addNotification({ type: 'info', message: '消息2' })
    const secondId = useUIStore.getState().notifications[1].id
    expect(firstId).toBeTruthy()
    expect(secondId).toBeTruthy()
  })

  it('removeNotification removes notification by id', () => {
    const { addNotification } = useUIStore.getState()
    addNotification({ type: 'error', message: '错误' })
    const id = useUIStore.getState().notifications[0].id
    const { removeNotification } = useUIStore.getState()
    removeNotification(id)
    expect(useUIStore.getState().notifications.length).toBe(0)
  })

  it('removeNotification does nothing for unknown id', () => {
    const { addNotification } = useUIStore.getState()
    addNotification({ type: 'warning', message: '警告' })
    const { removeNotification } = useUIStore.getState()
    removeNotification('nonexistent-id')
    expect(useUIStore.getState().notifications.length).toBe(1)
  })
})
