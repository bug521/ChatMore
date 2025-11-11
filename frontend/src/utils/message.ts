import { NMessage } from 'naive-ui'

let message: NMessage | null = null

export function setMessage(m: NMessage) {
  message = m
}

export function showMessage(text: string, type: 'success' | 'error' | 'warning' | 'info' = 'info') {
  if (!message) return
  if (type === 'success') {
    message.success(text)
  } else if (type === 'error') {
    message.error(text)
  } else if (type === 'warning') {
    message.warning(text)
  } else {
    message.info(text)
  }
}
