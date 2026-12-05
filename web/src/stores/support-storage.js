// 支持作者状态统一存储在 notepad. 命名空间下，避免飞牛同源网关跨应用污染。
export const SUPPORT_KEYS = {
  supportedVersion: 'notepad.donate_supported_version',
  supportedForever: 'notepad.donate_supported_forever',
  autoPromptVersion: 'notepad.donate_auto_prompt_version',
  bannerDismissedVersion: 'notepad.donate_banner_dismissed_version',
}

const LEGACY_APP_KEYS = {
  supported: 'notepad.donate_supported',
  promptSeen: 'notepad.donate_prompt_seen',
  supportSeen: 'notepad.donate_support_seen',
  promptDismissed: 'notepad.donate_prompt_dismissed',
  dismissedVersion: 'notepad.donate_dismissed_version',
  dismissedStart: 'notepad.donate_dismissed_start',
  bannerSeenVersion: 'notepad.donate_banner_seen_version',
  bannerDismissed: 'notepad.donate_banner_dismissed',
}

function read(storage, key) {
  try { return storage.getItem(key) || '' } catch { return '' }
}

function write(storage, key, value) {
  try { storage.setItem(key, value) } catch { /* 隐私模式下不可用，忽略 */ }
}

function remove(storage, key) {
  try { storage.removeItem(key) } catch { /* 隐私模式下不可用，忽略 */ }
}

export function migrateSupportStorage(storage) {
  const supportedVersion = read(storage, SUPPORT_KEYS.supportedVersion)
  const supportedForever = read(storage, SUPPORT_KEYS.supportedForever) === '1'
    || read(storage, LEGACY_APP_KEYS.supported) === '1'
    || !!supportedVersion

  if (supportedForever) write(storage, SUPPORT_KEYS.supportedForever, '1')

  const autoPromptVersion = read(storage, SUPPORT_KEYS.autoPromptVersion)
    || read(storage, LEGACY_APP_KEYS.dismissedVersion)
  if (autoPromptVersion) write(storage, SUPPORT_KEYS.autoPromptVersion, autoPromptVersion)

  const bannerDismissedVersion = read(storage, SUPPORT_KEYS.bannerDismissedVersion)
    || read(storage, LEGACY_APP_KEYS.bannerSeenVersion)
    || read(storage, LEGACY_APP_KEYS.bannerDismissed)
  if (bannerDismissedVersion) write(storage, SUPPORT_KEYS.bannerDismissedVersion, bannerDismissedVersion)

  // 只迁移/清理可证明属于 notepad 的旧前缀键；裸 donate_* 等键绝不读取或删除。
  Object.values(LEGACY_APP_KEYS).forEach(key => remove(storage, key))

  return { supportedVersion, supportedForever, autoPromptVersion, bannerDismissedVersion }
}

export function markSupported(storage, version) {
  if (version) write(storage, SUPPORT_KEYS.supportedVersion, version)
  write(storage, SUPPORT_KEYS.supportedForever, '1')
}

export function markAutoPromptVersion(storage, version) {
  if (version) write(storage, SUPPORT_KEYS.autoPromptVersion, version)
}

export function markBannerDismissed(storage, version) {
  if (version) write(storage, SUPPORT_KEYS.bannerDismissedVersion, version)
}

export function shouldAutoPrompt(state, version) {
  return !!version
    && !state.supportedForever
    && state.supportedVersion !== version
    && state.autoPromptVersion !== version
}

export function shouldShowBanner(state, version) {
  return !!version
    && state.supportedVersion !== version
    && state.bannerDismissedVersion !== version
}
