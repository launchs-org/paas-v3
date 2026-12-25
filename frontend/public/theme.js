// 描く前に表示の明るさを決める(最初に一瞬だけ明るくなるのを防ぐ)
;(function () {
  try {
    var dark = localStorage.getItem('launchs-theme') === 'dark'
    document.documentElement.classList.toggle('dark', dark)
    document.documentElement.style.colorScheme = dark ? 'dark' : 'light'
  } catch (error) {}
})()
