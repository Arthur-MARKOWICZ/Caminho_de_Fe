import { configure } from '@testing-library/react'

// findBy/waitFor wait up to 1s by default; with the CPU loaded (CI, go test in parallel) lazy admin
// pages and renders take longer. A higher limit only delays a real failure.
configure({ asyncUtilTimeout: 5000 })

// jsdom has no <dialog> modal API; this stub only toggles the `open` attribute.
HTMLDialogElement.prototype.showModal = function showModal() {
  this.setAttribute('open', '')
}
HTMLDialogElement.prototype.close = function close() {
  this.removeAttribute('open')
  this.dispatchEvent(new Event('close'))
}
