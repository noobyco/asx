(function () {
  const releaseTag = /^v?\d+\.\d+\.\d+(?:[-+][0-9A-Za-z.-]+)?$/
  const newest = 'v0.3.0'
  const described = {
    'v0.1.0': {
      label: 'First release',
      blurb: 'The first ASX release. macOS and Linux use the install command. Windows uses the zip attached to that release.',
      windows: 'zip'
    },
    'v0.2.0': {
      label: 'PowerShell install',
      blurb: 'Install ASX with one command on macOS, Linux, and Windows. Choose an older tag here when you want that build.',
      windows: 'powershell'
    },
    'v0.3.0': {
      label: 'Latest release',
      blurb: 'The terminal uses the same pink theme as this website, and the header shows the ASX logo.',
      windows: 'powershell'
    }
  }

  const versionSelect = document.querySelector('#version')
  const installCommand = document.querySelector('#install-command')
  const installNote = document.querySelector('#install-note')
  const defaultNote = installNote?.textContent
  const copyStatus = document.querySelector('#copy-status')
  let platform = 'macos'
  let tag = ''

  function canonical(value) {
    if (!value || value.toLowerCase() === 'latest') return ''
    const next = value.startsWith('v') ? value : 'v' + value
    return releaseTag.test(next) ? next : ''
  }

  function infoFor(current) {
    if (described[current || newest] && (!current || current === newest)) return described[current || newest]
    if (described[current]) return described[current]
    return {
      label: current,
      blurb: 'This tag is published. The guide below is the newest written documentation until notes for this tag are added.',
      windows: 'powershell'
    }
  }

  function unixCommand(current) {
    if (!current) return 'curl -fsSL https://noobyco.github.io/asx/install.sh | bash'
    return 'curl -fsSL https://noobyco.github.io/asx/install.sh | ASX_VERSION=' + current.slice(1) + ' bash'
  }

  function windowsCommand(current) {
    if (infoFor(current).windows === 'zip') return '.\\asx.exe init --shell pwsh --rc "$PROFILE"'
    if (!current) return 'powershell -c "irm https://raw.githubusercontent.com/noobyco/asx/main/docs/install.ps1 | iex"'
    return 'powershell -c "`$env:ASX_VERSION=\'' + current.slice(1) + '\'; irm https://raw.githubusercontent.com/noobyco/asx/main/docs/install.ps1 | iex"'
  }

  function commandFor(current, which) {
    return which === 'windows' ? windowsCommand(current) : unixCommand(current)
  }

  function releaseHref(current) {
    if (!current) return 'https://github.com/noobyco/asx/releases/latest'
    return 'https://github.com/noobyco/asx/releases/tag/' + current
  }

  function remember(next) {
    tag = next && releaseTag.test(next) ? next : ''
    try { localStorage.setItem('asx-version', tag) } catch (error) { /* private mode */ }
    const url = new URL(location.href)
    if (tag) url.searchParams.set('version', tag)
    else url.searchParams.delete('version')
    history.replaceState(null, '', url)
    versionSelect.value = tag
    document.querySelectorAll('[data-keep-version]').forEach(link => {
      const target = new URL(link.getAttribute('href'), location.href)
      if (tag) target.searchParams.set('version', tag)
      else target.searchParams.delete('version')
      link.href = target.pathname.split('/').pop() + target.search + target.hash
    })
  }

  function addTag(value) {
    const next = canonical(value)
    if (!next || [...versionSelect.options].some(option => option.value === next)) return
    const option = document.createElement('option')
    option.value = next
    option.textContent = next
    versionSelect.append(option)
  }

  function renderHome() {
    const info = infoFor(tag)
    const which = platform === 'windows' ? 'windows' : 'macos'
    installCommand.textContent = commandFor(tag, which)
    const kicker = document.querySelector('#release-kicker')
    kicker.textContent = tag ? 'ASX ' + tag : 'ASX ' + newest
    kicker.href = releaseHref(tag)
    installNote.textContent = tag ? 'The command checks the file, then installs it. Open a new terminal and run asx init.' : defaultNote
    if (info.windows === 'zip' && which === 'windows') {
      installNote.textContent = 'Download asx.exe from the release files, put it on your PATH, then run the command above.'
    }
    copyStatus.textContent = ''
    document.querySelectorAll('[data-platform]').forEach(button => {
      button.setAttribute('aria-pressed', String(button.dataset.platform === platform))
    })
  }

  function renderDocs() {
    const info = infoFor(tag)
    const shown = tag || newest
    document.querySelector('#picker-source').hidden = !!tag
    document.querySelector('#doc-kicker').textContent = tag ? shown : 'Latest · ' + newest
    document.querySelector('#doc-blurb').textContent = info.blurb
    const unix = document.querySelector('#doc-unix')
    const windows = document.querySelector('#doc-windows')
    unix.querySelector('code').textContent = unixCommand(tag)
    const windowsCode = windows.querySelector('code')
    const windowsLead = windows.querySelector('p')
    if (info.windows === 'zip') {
      windowsLead.textContent = 'On Windows, download asx.exe from the release files, put it on your PATH, then run:'
      windowsCode.textContent = windowsCommand(tag)
    } else {
      windowsLead.textContent = 'On Windows, paste this into PowerShell. It checks the file and puts asx.exe on your user PATH.'
      windowsCode.textContent = windowsCommand(tag)
    }
    const files = document.querySelector('#release-files')
    files.href = releaseHref(tag)
    files.textContent = tag ? 'Files for ' + tag : 'Latest release files'
  }

  function render() {
    if (document.body.dataset.page === 'home') renderHome()
    if (document.body.dataset.page === 'docs') renderDocs()
  }

  document.querySelectorAll('[data-platform]').forEach(button => {
    button.addEventListener('click', () => {
      platform = button.dataset.platform
      try { localStorage.setItem('asx-platform', platform) } catch (error) { /* private mode */ }
      render()
    })
  })

  const copy = document.querySelector('#copy')
  if (copy) {
    copy.addEventListener('click', async () => {
      try {
        await navigator.clipboard.writeText(installCommand.textContent)
        copyStatus.textContent = 'Copied.'
      } catch (error) {
        const range = document.createRange()
        range.selectNodeContents(installCommand)
        const selection = window.getSelection()
        selection.removeAllRanges()
        selection.addRange(range)
        copyStatus.textContent = 'Selected. Copy it with your keyboard.'
      }
    })
  }

  versionSelect.addEventListener('change', () => {
    remember(canonical(versionSelect.value))
    render()
  })

  const query = new URLSearchParams(location.search).get('version')
  let initial = ''
  let savedPlatform = ''
  if (query !== null) initial = canonical(query)
  try {
    if (query === null) initial = canonical(localStorage.getItem('asx-version') || '')
    savedPlatform = localStorage.getItem('asx-platform') || ''
  } catch (error) { /* private mode */ }
  if (savedPlatform === 'windows' || savedPlatform === 'macos') platform = savedPlatform
  else {
    const device = navigator.userAgentData?.platform || navigator.platform || ''
    if (/win/i.test(device)) platform = 'windows'
  }
  addTag('v0.3.0')
  addTag('v0.2.0')
  addTag('v0.1.0')
  remember(initial)
  render()

  async function loadTags() {
    try {
      const response = await fetch('https://api.github.com/repos/noobyco/asx/releases?per_page=100', {
        headers: { Accept: 'application/vnd.github+json' }
      })
      if (!response.ok) return
      for (const release of await response.json()) {
        if (!release.draft) addTag(release.tag_name)
      }
    } catch (error) { /* Latest still works offline. */ }
    if (tag) addTag(tag)
    versionSelect.value = tag
  }
  loadTags()
})()
