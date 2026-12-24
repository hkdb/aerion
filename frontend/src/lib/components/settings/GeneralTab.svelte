<script lang="ts">
  import Icon from '@iconify/svelte'
  import * as Select from '$lib/components/ui/select'
  import { Label } from '$lib/components/ui/label'
  import { Input } from '$lib/components/ui/input'
  import Switch from '$lib/components/ui/switch/Switch.svelte'
  import { _, setLocale } from '$lib/i18n'
  import { supportedLocales } from '$lib/i18n'
  import { getIsDarkActive, SYSTEM_PAIRS, isCustomSystemMode, makeCustomSystemMode, parseCustomSystemMode } from '$lib/stores/theme.svelte'
  import type { ThemeMode } from '$lib/stores/settings.svelte'
  import { getCustomThemes } from '$lib/stores/customThemes.svelte'

  interface Props {
    markAsReadDelaySeconds: number
    messageListDensity: string
    themeMode: string
    nativeTitleBar: boolean
    showTitleBar: boolean
    runBackground: boolean
    startHidden: boolean
    autostart: boolean
    language: string
    onDelayChange: (value: number) => void
    onDensityChange: (value: string) => void
    onThemeChange: (value: string) => void
    onTitleBarChange: (nativeTitleBar: boolean, showTitleBar: boolean) => void
    onRunBackgroundChange: (value: boolean) => void
    onStartHiddenChange: (value: boolean) => void
    onAutostartChange: (value: boolean) => void
    onLanguageChange: (value: string) => void
    accentBarUnread: boolean
    accentUnreadStyle: string
    showMessageListCircles: boolean
    showMessageListProfilePics: boolean
    alwaysShowMessageCheckbox: boolean
    showViewerCircles: boolean
    darkMailContent: boolean
    darkComposerBody: boolean
  }

  let {
    markAsReadDelaySeconds = $bindable(),
    messageListDensity = $bindable(),
    themeMode = $bindable(),
    nativeTitleBar = $bindable(),
    showTitleBar = $bindable(),
    runBackground = $bindable(),
    startHidden = $bindable(),
    autostart = $bindable(),
    language = $bindable(),
    onDelayChange,
    onDensityChange,
    onThemeChange,
    onTitleBarChange,
    onRunBackgroundChange,
    onStartHiddenChange,
    onAutostartChange,
    onLanguageChange,
    accentBarUnread = $bindable(),
    accentUnreadStyle = $bindable(),
    showMessageListCircles = $bindable(),
    showMessageListProfilePics = $bindable(),
    alwaysShowMessageCheckbox = $bindable(),
    showViewerCircles = $bindable(),
    darkMailContent = $bindable(),
    darkComposerBody = $bindable(),
  }: Props = $props()

  // Message list density options
  const densityOptions = $derived([
    { value: 'micro', label: $_('settingsGeneral.densityMicro') },
    { value: 'compact', label: $_('settingsGeneral.densityCompact') },
    { value: 'standard', label: $_('settingsGeneral.densityStandard') },
    { value: 'large', label: $_('settingsGeneral.densityLarge') },
  ])

  // Title bar options
  const titleBarOptions = $derived([
    { value: 'aerion', label: $_('settingsGeneral.titleBarAerion'), description: $_('settingsGeneral.titleBarAerionDesc') },
    { value: 'native', label: $_('settingsGeneral.titleBarNative'), description: $_('settingsGeneral.titleBarNativeDesc') },
    { value: 'disable', label: $_('settingsGeneral.titleBarDisable'), description: $_('settingsGeneral.titleBarDisableDesc') },
  ])

  const titleBarValue = $derived(
    nativeTitleBar ? 'native' : showTitleBar ? 'aerion' : 'disable'
  )

  // Theme mode options: System entries, then light palettes, then dark palettes.
  // The light/dark lists double as the sub-pickers for System (Custom).
  const systemThemeOptions = $derived([
    { value: 'system', label: $_('settingsGeneral.themeSystem') },
    { value: 'system-balanced', label: $_('settingsGeneral.themeSystemBalanced') },
    { value: 'system-adwaita', label: $_('settingsGeneral.themeSystemAdwaita') },
    { value: 'system-breeze', label: $_('settingsGeneral.themeSystemBreeze') },
    { value: 'system-solarized', label: $_('settingsGeneral.themeSystemSolarized') },
    { value: 'system-yaru', label: $_('settingsGeneral.themeSystemYaru') },
    { value: 'system-custom', label: $_('settingsGeneral.themeSystemCustom') },
  ])
  const lightThemeOptions = $derived([
    { value: 'light', label: $_('settingsGeneral.themeLight') },
    { value: 'light-blue', label: $_('settingsGeneral.themeLightBlue') },
    { value: 'light-orange', label: $_('settingsGeneral.themeLightOrange') },
    { value: 'light-balanced', label: $_('settingsGeneral.themeLightBalanced') },
    { value: 'adwaita-light', label: 'Adwaita (Light)' },
    { value: 'breeze-light', label: 'Breeze (Light)' },
    { value: 'catppuccin-latte', label: 'Catppuccin Latte' },
    { value: 'github-light', label: 'GitHub (Light)' },
    { value: 'nord-light', label: 'Nord (Light)' },
    { value: 'pop-light', label: 'Pop! (Light)' },
    { value: 'solarized-light', label: 'Solarized (Light)' },
    { value: 'vs-code-light', label: 'VS Code (Light)' },
    { value: 'yaru-light', label: 'Yaru (Light)' },
    ...customThemeOptions('light'),
  ])
  const darkThemeOptions = $derived([
    { value: 'dark', label: $_('settingsGeneral.themeDark') },
    { value: 'dark-gray', label: $_('settingsGeneral.themeDarkGray') },
    { value: 'dark-balanced', label: $_('settingsGeneral.themeDarkBalanced') },
    { value: 'adwaita-dark', label: 'Adwaita (Dark)' },
    { value: 'breeze-dark', label: 'Breeze (Dark)' },
    { value: 'catppuccin-frappe', label: 'Catppuccin Frappé' },
    { value: 'catppuccin-macchiato', label: 'Catppuccin Macchiato' },
    { value: 'catppuccin-mocha', label: 'Catppuccin Mocha' },
    { value: 'dracula', label: 'Dracula' },
    { value: 'github-dark', label: 'GitHub (Dark)' },
    { value: 'github-soft-dark', label: 'GitHub (Soft Dark)' },
    { value: 'nord-dark', label: 'Nord (Dark)' },
    { value: 'pop-dark', label: 'Pop! (Dark)' },
    { value: 'solarized-dark', label: 'Solarized (Dark)' },
    { value: 'tokyo-night', label: 'Tokyo Night' },
    { value: 'vs-code-dark', label: 'VS Code (Dark)' },
    { value: 'yaru-dark', label: 'Yaru (Dark)' },
    ...customThemeOptions('dark'),
  ])
  const themeModeOptions = $derived([...systemThemeOptions, ...lightThemeOptions, ...darkThemeOptions])

  // User theme files (<config>/themes/*.css) join the list of their scheme,
  // labelled by file name; the backend has already validated and sorted them.
  function customThemeOptions(scheme: 'light' | 'dark') {
    return getCustomThemes()
      .filter(t => t.scheme === scheme)
      .map(t => ({ value: t.id, label: t.name }))
  }

  // System (Custom) is stored as `system:<light>:<dark>`; the main picker shows
  // it as the single 'system-custom' entry and the two sub-pickers edit the pair.
  const pickerValue = $derived(isCustomSystemMode(themeMode) ? 'system-custom' : themeMode)
  const customPair = $derived(parseCustomSystemMode(themeMode) ?? { light: 'light' as ThemeMode, dark: 'dark' as ThemeMode })

  function getDensityLabel(value: string): string {
    return densityOptions.find(opt => opt.value === value)?.label || value
  }

  function getThemeModeLabel(value: string): string {
    return themeModeOptions.find(opt => opt.value === value)?.label || value
  }

  // Language picker
  function getLanguageLabel(code: string): string {
    return supportedLocales.find(l => l.code === code)?.name || code || 'English'
  }

  function handleDensityChange(value: string) {
    messageListDensity = value
    onDensityChange?.(value)
  }

  function handleThemeChange(value: string) {
    if (value === 'system-custom') {
      // Seed the pair from the current fixed System variant when there is one.
      const seed = SYSTEM_PAIRS[themeMode as ThemeMode] ?? customPair
      value = makeCustomSystemMode(seed.light, seed.dark)
    }
    themeMode = value
    onThemeChange?.(value)
  }

  function handleCustomLightChange(value: string) {
    handleThemeChange(makeCustomSystemMode(value as ThemeMode, customPair.dark))
  }

  function handleCustomDarkChange(value: string) {
    handleThemeChange(makeCustomSystemMode(customPair.light, value as ThemeMode))
  }

  function getLightThemeLabel(value: string): string {
    return lightThemeOptions.find(opt => opt.value === value)?.label || value
  }

  function getDarkThemeLabel(value: string): string {
    return darkThemeOptions.find(opt => opt.value === value)?.label || value
  }

  function handleTitleBarChange(value: string) {
    switch (value) {
      case 'aerion':
        nativeTitleBar = false
        showTitleBar = true
        break
      case 'native':
        nativeTitleBar = true
        showTitleBar = false
        break
      case 'disable':
        nativeTitleBar = false
        showTitleBar = false
        break
    }
    onTitleBarChange?.(nativeTitleBar, showTitleBar)
  }

  function getTitleBarLabel(value: string): string {
    return titleBarOptions.find(opt => opt.value === value)?.label || value
  }

  function handleDelayInput(e: Event) {
    const target = e.target as HTMLInputElement
    const value = parseFloat(target.value)
    markAsReadDelaySeconds = value
    onDelayChange?.(value)
  }

  function handleRunBackgroundChange(value: boolean) {
    runBackground = value
    if (!value) {
      startHidden = false
    }
    onRunBackgroundChange?.(value)
  }

  function handleStartHiddenChange(value: boolean) {
    startHidden = value
    if (value && !runBackground) {
      runBackground = true
      onRunBackgroundChange?.(true)
    }
    onStartHiddenChange?.(value)
  }

  function handleAutostartChange(value: boolean) {
    autostart = value
    onAutostartChange?.(value)
  }

  function handleLanguageChange(value: string) {
    language = value
    // Apply immediately for live preview
    setLocale(value)
    onLanguageChange?.(value)
  }


</script>

<div class="space-y-6">
  <!-- Display Section -->
  <div class="space-y-4">
    <h3 class="text-sm font-medium flex items-center gap-2">
      <Icon icon="mdi:format-size" class="w-4 h-4" />
      {$_('settingsGeneral.display')}
    </h3>

    <div class="space-y-2">
      <Label>{$_('settingsGeneral.titleBar')}</Label>
      <Select.Root value={titleBarValue} onValueChange={handleTitleBarChange}>
        <Select.Trigger>
          <Select.Value>
            {getTitleBarLabel(titleBarValue)}
          </Select.Value>
        </Select.Trigger>
        <Select.Content>
          {#each titleBarOptions as opt (opt.value)}
            <Select.Item value={opt.value} label={opt.label} />
          {/each}
        </Select.Content>
      </Select.Root>
      <p class="text-xs text-muted-foreground">
        {$_('settingsGeneral.titleBarHelp')}
      </p>
    </div>

    <div class="space-y-2">
      <Label>{$_('settingsGeneral.language')}</Label>
      <Select.Root value={language || 'en'} onValueChange={handleLanguageChange}>
        <Select.Trigger>
          <Select.Value>
            {getLanguageLabel(language || 'en')}
          </Select.Value>
        </Select.Trigger>
        <Select.Content>
          {#each supportedLocales as loc (loc.code)}
            <Select.Item value={loc.code} label={loc.name} />
          {/each}
        </Select.Content>
      </Select.Root>
    </div>

    <div class="space-y-2">
      <Label>{$_('settingsGeneral.theme')}</Label>
      <Select.Root value={pickerValue} onValueChange={handleThemeChange}>
        <Select.Trigger>
          <Select.Value placeholder={$_('settingsGeneral.selectTheme')}>
            {getThemeModeLabel(pickerValue)}
          </Select.Value>
        </Select.Trigger>
        <Select.Content>
          {#each themeModeOptions as opt (opt.value)}
            <Select.Item value={opt.value} label={opt.label} />
          {/each}
        </Select.Content>
      </Select.Root>
      <p class="text-xs text-muted-foreground">
        {$_('settingsGeneral.themeHelp')}
      </p>
      {#if isCustomSystemMode(themeMode)}
        <!-- System (Custom): the light and dark halves of the pair, side by side -->
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3 pl-4 pt-1">
          <div class="space-y-2">
            <Label>{$_('settingsGeneral.themeCustomLight')}</Label>
            <Select.Root value={customPair.light} onValueChange={handleCustomLightChange}>
              <Select.Trigger>
                <Select.Value>{getLightThemeLabel(customPair.light)}</Select.Value>
              </Select.Trigger>
              <Select.Content>
                {#each lightThemeOptions as opt (opt.value)}
                  <Select.Item value={opt.value} label={opt.label} />
                {/each}
              </Select.Content>
            </Select.Root>
          </div>
          <div class="space-y-2">
            <Label>{$_('settingsGeneral.themeCustomDark')}</Label>
            <Select.Root value={customPair.dark} onValueChange={handleCustomDarkChange}>
              <Select.Trigger>
                <Select.Value>{getDarkThemeLabel(customPair.dark)}</Select.Value>
              </Select.Trigger>
              <Select.Content>
                {#each darkThemeOptions as opt (opt.value)}
                  <Select.Item value={opt.value} label={opt.label} />
                {/each}
              </Select.Content>
            </Select.Root>
          </div>
        </div>
      {/if}
    </div>

    <!-- Dark mail content — only relevant when a dark theme is active -->
    {#if getIsDarkActive()}
      <div class="space-y-2">
        <div class="flex items-center justify-between">
          <div>
            <Label for="dark-mail-content">{$_('settingsGeneral.darkMailContent')}</Label>
            <p class="text-xs text-muted-foreground">
              {$_('settingsGeneral.darkMailContentHelp')}
            </p>
          </div>
          <Switch
            id="dark-mail-content"
            bind:checked={darkMailContent}
          />
        </div>
      </div>

      <!-- Dark composer body — keep the composer message body white by default in dark mode -->
      <div class="space-y-2">
        <div class="flex items-center justify-between">
          <div>
            <Label for="dark-composer-body">{$_('settingsGeneral.darkComposerBody')}</Label>
            <p class="text-xs text-muted-foreground">
              {$_('settingsGeneral.darkComposerBodyHelp')}
            </p>
          </div>
          <Switch
            id="dark-composer-body"
            bind:checked={darkComposerBody}
          />
        </div>
      </div>
    {/if}

    <!-- Always show checkbox next to message — reserve the fixed checkbox
         column instead of the hover/swipe slide-reveal -->
    <div class="space-y-2">
      <div class="flex items-center justify-between">
        <div>
          <Label for="always-show-message-checkbox">{$_('settingsGeneral.alwaysShowCheckbox')}</Label>
          <p class="text-xs text-muted-foreground">
            {$_('settingsGeneral.alwaysShowCheckboxHelp')}
          </p>
        </div>
        <Switch
          id="always-show-message-checkbox"
          bind:checked={alwaysShowMessageCheckbox}
        />
      </div>
    </div>

    <!-- Show colored circles in message list -->
    <div class="space-y-2">
      <div class="flex items-center justify-between">
        <div>
          <Label for="show-message-list-circles">{$_('settingsGeneral.showMessageListCircles')}</Label>
          <p class="text-xs text-muted-foreground">
            {$_('settingsGeneral.showMessageListCirclesHelp')}
          </p>
        </div>
        <Switch
          id="show-message-list-circles"
          bind:checked={showMessageListCircles}
        />
      </div>
    </div>

    <!-- Show colored circles in conversation viewer -->
    <div class="space-y-2">
      <div class="flex items-center justify-between">
        <div>
          <Label for="show-viewer-circles">{$_('settingsGeneral.showViewerCircles')}</Label>
          <p class="text-xs text-muted-foreground">
            {$_('settingsGeneral.showViewerCirclesHelp')}
          </p>
        </div>
        <Switch
          id="show-viewer-circles"
          bind:checked={showViewerCircles}
        />
      </div>
    </div>

    <!-- Show contact profile pictures in message list -->
    <div class="space-y-2">
      <div class="flex items-center justify-between">
        <div>
          <Label for="show-message-list-profile-pics">{$_('settingsGeneral.showMessageListProfilePics')}</Label>
          <p class="text-xs text-muted-foreground">
            {$_('settingsGeneral.showMessageListProfilePicsHelp')}
          </p>
        </div>
        <Switch
          id="show-message-list-profile-pics"
          bind:checked={showMessageListProfilePics}
        />
      </div>
    </div>

    <!-- Accent bar for unread messages -->
    <div class="space-y-2">
      <div class="flex items-center justify-between">
        <div>
          <Label for="accent-bar-unread">{$_('settingsGeneral.accentBarUnread')}</Label>
          <p class="text-xs text-muted-foreground">
            {$_('settingsGeneral.accentBarUnreadHelp')}
          </p>
        </div>
        <Switch
          id="accent-bar-unread"
          bind:checked={accentBarUnread}
        />
      </div>
      {#if accentBarUnread}
        <Select.Root value={accentUnreadStyle} onValueChange={(v) => { if (v) accentUnreadStyle = v }}>
          <Select.Trigger>
            <Select.Value>
              {accentUnreadStyle === 'bar' ? $_('settingsGeneral.accentStyleBar') : accentUnreadStyle === 'glowdot' ? $_('settingsGeneral.accentStyleGlowDot') : $_('settingsGeneral.accentStyleDot')}
            </Select.Value>
          </Select.Trigger>
          <Select.Content>
            <Select.Item value="dot" label={$_('settingsGeneral.accentStyleDot')} />
            <Select.Item value="glowdot" label={$_('settingsGeneral.accentStyleGlowDot')} />
            <Select.Item value="bar" label={$_('settingsGeneral.accentStyleBar')} />
          </Select.Content>
        </Select.Root>
      {/if}
    </div>

    <div class="space-y-2">
      <Label>{$_('settingsGeneral.messageListDensity')}</Label>
      <Select.Root value={messageListDensity} onValueChange={handleDensityChange}>
        <Select.Trigger>
          <Select.Value placeholder={$_('settingsGeneral.selectDensity')}>
            {getDensityLabel(messageListDensity)}
          </Select.Value>
        </Select.Trigger>
        <Select.Content>
          {#each densityOptions as opt (opt.value)}
            <Select.Item value={opt.value} label={opt.label} />
          {/each}
        </Select.Content>
      </Select.Root>
      <p class="text-xs text-muted-foreground">
        {$_('settingsGeneral.messageListDensityHelp')}
      </p>
    </div>
  </div>

  <!-- Divider -->
  <div class="border-t border-border"></div>

  <!-- Mark as Read Section -->
  <div class="space-y-4">
    <h3 class="text-sm font-medium flex items-center gap-2">
      <Icon icon="mdi:email-open-outline" class="w-4 h-4" />
      {$_('settingsGeneral.markAsRead')}
    </h3>

    <div class="space-y-2">
      <Label>{$_('settingsGeneral.markAsReadAfter')}</Label>
      <div class="flex items-center gap-2">
        <Input
          type="number"
          value={markAsReadDelaySeconds}
          oninput={handleDelayInput}
          min={-1}
          max={5}
          step={0.1}
          class="w-24"
        />
        <span class="text-sm text-muted-foreground">{$_('common.seconds')}</span>
      </div>
      <p class="text-xs text-muted-foreground">
        {$_('settingsGeneral.markAsReadHelp')}
      </p>
    </div>
  </div>

  <!-- Divider -->
  <div class="border-t border-border"></div>

  <!-- Background Section -->
  <div class="space-y-4">
    <h3 class="text-sm font-medium flex items-center gap-2">
      <Icon icon="mdi:application-cog-outline" class="w-4 h-4" />
      {$_('settingsGeneral.background')}
    </h3>

    <div class="space-y-2">
      <div class="flex items-center justify-between">
        <div class="space-y-0.5">
          <Label for="run-background">{$_('settingsGeneral.runInBackground')}</Label>
          <p class="text-xs text-muted-foreground">
            {$_('settingsGeneral.runInBackgroundHelp')}
          </p>
        </div>
        <Switch
          id="run-background"
          bind:checked={runBackground}
          onCheckedChange={handleRunBackgroundChange}
        />
      </div>
    </div>

    <div class="space-y-2">
      <div class="flex items-center justify-between">
        <div class="space-y-0.5">
          <Label for="start-hidden" class={!runBackground ? 'text-muted-foreground' : ''}>{$_('settingsGeneral.startHidden')}</Label>
          <p class="text-xs text-muted-foreground">
            {$_('settingsGeneral.startHiddenHelp')}
          </p>
        </div>
        <Switch
          id="start-hidden"
          bind:checked={startHidden}
          onCheckedChange={handleStartHiddenChange}
          disabled={!runBackground}
        />
      </div>
    </div>
  </div>

  <!-- Divider -->
  <div class="border-t border-border"></div>

  <!-- Startup Section -->
  <div class="space-y-4">
    <h3 class="text-sm font-medium flex items-center gap-2">
      <Icon icon="mdi:power" class="w-4 h-4" />
      {$_('settingsGeneral.startup')}
    </h3>

    <div class="space-y-2">
      <div class="flex items-center justify-between">
        <div class="space-y-0.5">
          <Label for="autostart">{$_('settingsGeneral.autostartOnLogin')}</Label>
          <p class="text-xs text-muted-foreground">
            {$_('settingsGeneral.autostartHelp')}
          </p>
        </div>
        <Switch
          id="autostart"
          bind:checked={autostart}
          onCheckedChange={handleAutostartChange}
        />
      </div>
    </div>
  </div>

</div>

