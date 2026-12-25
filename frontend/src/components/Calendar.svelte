<script lang="ts">
  /**
   * @fileoverview Interactive calendar grid and agenda scheduling component.
   *
   * Supports monthly, yearly, and decade views, date selection, agenda event management,
   * and expired past event pruning.
   */

  import { onMount, onDestroy, getContext } from 'svelte'
  import {
    ChevronLeft,
    ChevronRight,
    ChevronDown,
    CalendarDays,
    Plus,
    Trash2,
    ListFilter,
    Calendar as CalendarIcon,
    RefreshCw,
    SlidersHorizontal,
    Flag,
    Clock,
    Columns3,
    LayoutGrid,
    List
  } from 'lucide-svelte'
  import {
    calendarStore,
    calendarPendingActionStore,
    googleCalendarStatusStore,
    googleCalendarsStore,
    holidayCountriesStore,
    setSelectedCalendarDate,
    addCalendarEvent,
    updateCalendarEvent,
    deleteCalendarEvent,
    deleteEventOccurrence,
    deleteSeriesFromDate,
    updateEventOccurrence,
    splitRecurringSeries,
    discardPastCalendarEvents,
    addCalendarFeed,
    removeCalendarFeed,
    syncAllCalendarFeeds,
    loadHolidayCountries,
    syncPublicHolidays,
    refreshGoogleCalendarStatus,
    connectGoogleCalendar,
    disconnectGoogleCalendar,
    syncGoogleCalendar,
    maybeAutoSyncGoogleCalendar,
    ensureGoogleRangeLoaded,
    createGoogleCalendarEvent,
    updateGoogleCalendarEvent,
    deleteGoogleCalendarEvent,
    toggleGoogleCalendarVisibility,
    isCalendarEventPast,
    formatDateKey,
    type CalendarEvent,
    type RecurrenceRule
  } from '../stores/calendarStore'
  import CalendarPage, {
    config as calendarConfig
  } from '../pages/CalendarPage.svelte'
  import BentoCard from './BentoCard.svelte'
  import PageHeader from './PageHeader.svelte'
  import HeaderActionButton from './HeaderActionButton.svelte'
  import ScrollView from './ScrollView.svelte'
  import ActionCapsule from './ActionCapsule.svelte'
  import DrawerPanel from './DrawerPanel.svelte'
  import CustomSelect from './CustomSelect.svelte'
  import ToggleSwitch from './ToggleSwitch.svelte'
  import SearchInput from './SearchInput.svelte'
  import CalendarGrid from './calendar/CalendarGrid.svelte'
  import CalendarTimeGrid from './calendar/CalendarTimeGrid.svelte'
  import CalendarEventModal, {
    type EditScope,
    type RepeatPreset
  } from './calendar/CalendarEventModal.svelte'
  import CalendarEventPopover from './calendar/CalendarEventPopover.svelte'
  import {
    addDaysToKey,
    expandEventOccurrences,
    getNextOccurrenceOnOrAfter,
    parseDateKey,
    type CalendarOccurrence,
    type RecurrenceFreq,
    type RecurrenceWeekday
  } from './calendar/recurrenceEngine'
  import {
    getMonthLeadingBlanks,
    getOrderedWeekdayLabels,
    getWeekDateKeys
  } from './calendar/calendarLayout'
  import HorizontalTabSelection, {
    type TabItem
  } from './HorizontalTabSelection.svelte'
  import AgendaEventCard from './AgendaEventCard.svelte'
  import {
    dateFormatStore,
    formatUserDate,
    pageVisibilityStore,
    holidaySourceStore,
    holidayCountryStore,
    tStore,
    type IslandConfig
  } from '../store'
  import {
    calendarDefaultReminderStore,
    calendarDefaultViewStore,
    calendarFirstDayStore,
    hiddenGoogleCalendarIdsStore
  } from '../stores/settings'
  import { islandTooltip } from '../services/islandTooltip'

  let {
    expanded = false,
    variant = 'widget',
    showGoToCalendar = false,
    onOpenCalendar
  }: {
    expanded?: boolean
    variant?: 'widget' | 'page'
    showGoToCalendar?: boolean
    onOpenCalendar?: () => void
  } = $props()

  const navigate = getContext<
    | ((page: unknown, pageConfig: IslandConfig, expand?: boolean) => void)
    | undefined
  >('navigate')

  type CalendarTab = 'day' | 'week' | 'month' | 'agenda' | 'holidays'

  let realToday = $state(new Date())
  let viewDate = $state(new Date())
  let viewMode = $state<'month' | 'year' | 'decade'>('month')
  let activeTab = $state<CalendarTab>('month')
  let workWeekOnly = $state(false)
  let agendaFilter = $state<'all' | 'today' | 'upcoming'>('all')
  let holidayFilter = $state<'upcoming' | 'all'>('upcoming')
  let agendaSearch = $state('')
  let holidaySearch = $state('')
  let sourceFilter = $state<'all' | 'local' | 'google' | 'ical'>('all')

  // Sources & Sync drawer state
  let showSourcesDrawer = $state(false)
  let feedName = $state('')
  let feedUrl = $state('')

  const countryOptions = $derived(
    $holidayCountriesStore.length > 0
      ? $holidayCountriesStore.map((c) => ({
          value: c.countryCode,
          label: `${c.name} (${c.countryCode})`
        }))
      : [{ value: $holidayCountryStore, label: $holidayCountryStore }]
  )

  // Event detail popover state
  let inspectedEvent = $state<CalendarEvent | null>(null)
  let inspectedDate = $state('')
  let isPopoverOpen = $state(false)

  // Event modal state
  let eventModalRef = $state<{ buildRuleFromForm: () => RecurrenceRule | undefined } | null>(null)
  let isModalOpen = $state(false)
  let modalMode = $state<'create' | 'edit'>('create')
  let editingEventId = $state<string | null>(null)
  let editingOccurrenceDate = $state('')
  let editingSource = $state<'local' | 'google'>('local')
  let editingGoogleEventId = $state('')
  let editingGoogleRecurringId = $state('')
  let editingGoogleCalendarId = $state('')
  let editingCalendarName = $state('')
  let editingIsRecurring = $state(false)

  let formTargetCalendarId = $state('local')
  let formTitle = $state('')
  let formDate = $state(formatDateKey(new Date()))
  let formEndDate = $state(formatDateKey(new Date()))
  let formStartTime = $state('09:00')
  let formEndTime = $state('10:00')
  let formIsAllDay = $state(false)
  let formColor = $state<CalendarEvent['color']>('indigo')
  let formLocation = $state('')
  let formDescription = $state('')
  let formRepeatPreset = $state<RepeatPreset>('none')
  let formCustomFreq = $state<RecurrenceFreq>('weekly')
  let formCustomInterval = $state(1)
  let formCustomByDay = $state<RecurrenceWeekday[]>([])
  let formCustomEndMode = $state<'never' | 'until' | 'count'>('never')
  let formCustomUntil = $state('')
  let formCustomCount = $state(10)
  let formReminderMinutes = $state<number | null>(10)

  let canWriteGoogle = $derived(
    Boolean(
      $googleCalendarStatusStore.connected &&
        $googleCalendarStatusStore.hasWriteAccess
    )
  )

  let writableGoogleCalendars = $derived(
    canWriteGoogle
      ? $googleCalendarsStore.filter((c) => c.canEdit && !c.isHoliday)
      : []
  )

  let visibleEvents = $derived.by(() => {
    const hidden = new Set($hiddenGoogleCalendarIdsStore)
    return $calendarStore.events.filter(
      (e) =>
        e.source !== 'google' ||
        !e.calendarId ||
        !hidden.has(e.calendarId)
    )
  })

  let calendarTabs: TabItem<CalendarTab>[] = $derived(
    [
      {
        id: 'day' as const,
        label: $tStore('calendar.view_day'),
        icon: Clock,
        tooltip: ''
      },
      {
        id: 'week' as const,
        label: $tStore('calendar.view_week'),
        icon: Columns3,
        tooltip: ''
      },
      {
        id: 'month' as const,
        label: $tStore('calendar.view_month'),
        icon: CalendarDays,
        tooltip: ''
      },
      {
        id: 'agenda' as const,
        label: $tStore('calendar.agenda_tab'),
        icon: ListFilter,
        tooltip: ''
      },
      ...($holidaySourceStore !== 'off'
        ? [
            {
              id: 'holidays' as const,
              label: $tStore('calendar.holidays_tab'),
              icon: Flag,
              tooltip: ''
            }
          ]
        : [])
    ]
  )

  function syncActiveTabOnHolidayToggle() {
    if ($holidaySourceStore === 'off' && activeTab === 'holidays') {
      activeTab = 'month'
    }
  }
  $effect(syncActiveTabOnHolidayToggle)

  let agendaFilterTabs: TabItem<'all' | 'today' | 'upcoming'>[] = $derived([
    { id: 'all', label: $tStore('common.all'), tooltip: '' },
    { id: 'today', label: $tStore('common.today'), tooltip: '' },
    { id: 'upcoming', label: $tStore('calendar.filter_upcoming'), tooltip: '' }
  ])

  let holidayFilterTabs: TabItem<'upcoming' | 'all'>[] = $derived([
    { id: 'upcoming', label: $tStore('calendar.filter_upcoming'), tooltip: '' },
    { id: 'all', label: $tStore('common.all'), tooltip: '' }
  ])

  let midnightTimeout: ReturnType<typeof setTimeout> | null = null

  function scheduleMidnightRollover() {
    const now = new Date()
    const nextMidnight = new Date(
      now.getFullYear(),
      now.getMonth(),
      now.getDate() + 1,
      0,
      0,
      0,
      100
    ).getTime()
    midnightTimeout = setTimeout(
      () => {
        if (!document.hidden) {
          realToday = new Date()
        }
        scheduleMidnightRollover()
      },
      Math.max(1000, nextMidnight - Date.now())
    )
  }

  const GOOGLE_POLL_INTERVAL_MS = 120_000
  let googleSyncInterval: ReturnType<typeof setInterval> | null = null

  let agendaFiltersOpen = $state(false)

  let agendaViewMode = $state<'grid' | 'list'>(
    typeof localStorage !== 'undefined' &&
      localStorage.getItem('vinta.calendarAgendaViewMode') === 'list'
      ? 'list'
      : 'grid'
  )

  function toggleAgendaViewMode() {
    agendaViewMode = agendaViewMode === 'grid' ? 'list' : 'grid'
    if (typeof localStorage !== 'undefined') {
      localStorage.setItem('vinta.calendarAgendaViewMode', agendaViewMode)
    }
  }

  function handleCalendarWindowFocus() {
    maybeAutoSyncGoogleCalendar()
  }

  function handleCalendarVisibilityChange() {
    if (document.visibilityState === 'visible') {
      maybeAutoSyncGoogleCalendar()
    }
  }

  onMount(() => {
    const defView = $calendarDefaultViewStore
    if (defView === 'workWeek') {
      activeTab = 'week'
      workWeekOnly = true
    } else if (defView === 'day' || defView === 'week' || defView === 'month' || defView === 'agenda') {
      activeTab = defView
    }
    void loadHolidayCountries()
    void syncPublicHolidays()
    void refreshGoogleCalendarStatus().then(() => {
      if ($googleCalendarStatusStore.connected) {
        maybeAutoSyncGoogleCalendar()
      }
    })
    window.addEventListener('focus', handleCalendarWindowFocus)
    document.addEventListener('visibilitychange', handleCalendarVisibilityChange)
    googleSyncInterval = setInterval(() => {
      if (document.visibilityState === 'visible') {
        maybeAutoSyncGoogleCalendar(90_000)
      }
    }, GOOGLE_POLL_INTERVAL_MS)
    scheduleMidnightRollover()
  })

  function handleCalendarKeydown(e: KeyboardEvent) {
    if (variant !== 'page' || !expanded || isModalOpen || isPopoverOpen || showSourcesDrawer) {
      return
    }
    const target = e.target as HTMLElement | null
    if (
      target &&
      (target.tagName === 'INPUT' ||
        target.tagName === 'TEXTAREA' ||
        target.isContentEditable)
    ) {
      return
    }
    if (e.key === 't' || e.key === 'T') {
      e.preventDefault()
      jumpToToday()
    } else if (e.key === 'n' || e.key === 'N') {
      e.preventDefault()
      handleOpenAddModal($calendarStore.selectedDate)
    } else if (e.key === 'ArrowLeft') {
      e.preventDefault()
      handlePrev()
    } else if (e.key === 'ArrowRight') {
      e.preventDefault()
      handleNext()
    }
  }

  onDestroy(() => {
    if (midnightTimeout) clearTimeout(midnightTimeout)
    if (googleSyncInterval) clearInterval(googleSyncInterval)
    window.removeEventListener('focus', handleCalendarWindowFocus)
    document.removeEventListener('visibilitychange', handleCalendarVisibilityChange)
  })

  /**
   * Derives the active display year currently viewed in the calendar grid.
   *
   * @returns Full four-digit year number.
   */
  function computeViewYear(): number {
    return viewDate.getFullYear()
  }
  let viewYear = $derived.by(computeViewYear)

  /**
   * Derives zero-indexed month number (0-11) currently viewed in the calendar grid.
   *
   * @returns Month index.
   */
  function computeViewMonth(): number {
    return viewDate.getMonth()
  }
  let viewMonth = $derived.by(computeViewMonth)

  /**
   * Checks whether the calendar view currently displays the present real-world month and year.
   *
   * @returns True if view matches current system date.
   */
  function computeIsCurrentMonth(): boolean {
    return (
      viewYear === realToday.getFullYear() &&
      viewMonth === realToday.getMonth() &&
      viewMode === 'month'
    )
  }
  let isCurrentMonth = $derived.by(computeIsCurrentMonth)

  const monthNames = [
    'Jan',
    'Feb',
    'Mar',
    'Apr',
    'May',
    'Jun',
    'Jul',
    'Aug',
    'Sep',
    'Oct',
    'Nov',
    'Dec'
  ]

  let weekDays = $derived(getOrderedWeekdayLabels($calendarFirstDayStore))

  let weekDateKeys = $derived(
    getWeekDateKeys(viewDate, $calendarFirstDayStore, workWeekOnly)
  )

  let monthRangeStart = $derived(
    `${viewYear}-${String(viewMonth + 1).padStart(2, '0')}-01`
  )
  let monthRangeEnd = $derived(
    `${viewYear}-${String(viewMonth + 1).padStart(2, '0')}-${String(new Date(viewYear, viewMonth + 1, 0).getDate()).padStart(2, '0')}`
  )

  let monthOccurrences = $derived.by(() =>
    expandEventOccurrences(visibleEvents, monthRangeStart, monthRangeEnd)
  )

  let weekOccurrences = $derived.by(() =>
    weekDateKeys.length > 0
      ? expandEventOccurrences(
          visibleEvents,
          weekDateKeys[0],
          weekDateKeys[weekDateKeys.length - 1]
        )
      : []
  )

  let dayOccurrences = $derived.by(() =>
    expandEventOccurrences(
      visibleEvents,
      $calendarStore.selectedDate,
      $calendarStore.selectedDate
    )
  )

  function fetchVisibleGoogleRange() {
    if (!$googleCalendarStatusStore.connected || variant !== 'page') return
    if (activeTab === 'month') {
      void ensureGoogleRangeLoaded(monthRangeStart, monthRangeEnd)
    } else if (activeTab === 'week' && weekDateKeys.length > 0) {
      void ensureGoogleRangeLoaded(
        weekDateKeys[0],
        weekDateKeys[weekDateKeys.length - 1]
      )
    } else if (activeTab === 'day') {
      void ensureGoogleRangeLoaded(
        $calendarStore.selectedDate,
        $calendarStore.selectedDate
      )
    }
  }
  $effect(fetchVisibleGoogleRange)

  /**
   * Computes localized month and year header label (e.g. "November 2026").
   *
   * @returns Formatted month-year title string.
   */
  function computeHeaderTitle(): string {
    if (viewMode === 'month') {
      return viewDate.toLocaleDateString(undefined, {
        month: 'long',
        year: 'numeric'
      })
    }
    if (viewMode === 'year') {
      return viewYear.toString()
    }
    const startYear = Math.floor(viewYear / 10) * 10 - 1
    return `${startYear} - ${startYear + 11}`
  }
  let headerTitle = $derived.by(computeHeaderTitle)

  /**
   * Computes zero-based day-of-week index for the first day of the viewed month.
   *
   * @returns Integer from 0 (Sunday) to 6 (Saturday).
   */
  function computeFirstDayOfWeek(): number {
    return getMonthLeadingBlanks(viewYear, viewMonth, $calendarFirstDayStore)
  }
  let firstDayOfWeek = $derived.by(computeFirstDayOfWeek)

  /**
   * Calculates total number of days in the currently viewed month.
   *
   * @returns Day count (28, 29, 30, or 31).
   */
  function computeTotalDaysInMonth(): number {
    return new Date(viewYear, viewMonth + 1, 0).getDate()
  }
  let totalDaysInMonth = $derived.by(computeTotalDaysInMonth)

  /**
   * Generates padding blank slots preceding the first day of the month for grid alignment.
   *
   * @returns Array of dummy indices.
   */
  function computeBlanks(): null[] {
    return Array(firstDayOfWeek).fill(null)
  }
  let blanks = $derived.by(computeBlanks)

  /**
   * Generates an array of day numbers (1..N) representing each day of the active month.
   *
   * @returns Array of consecutive day integers.
   */
  function computeDaysArray(): number[] {
    return Array.from({ length: totalDaysInMonth }, (_, i) => i + 1)
  }
  let daysArray = $derived.by(computeDaysArray)

  /**
   * Generates a 10-year span array centered on current view for decade-mode navigation.
   *
   * @returns Array of year numbers.
   */
  function computeDecadeYears(): number[] {
    const startYear = Math.floor(viewYear / 10) * 10 - 1
    return Array.from({ length: 12 }, (_, i) => startYear + i)
  }
  let decadeYears = $derived.by(computeDecadeYears)

  /**
   * Filters calendar events scheduled on the user's actively selected date.
   *
   * @returns Array of events matching selected date.
   */
  function computeSelectedDateEvents(): CalendarEvent[] {
    return dayOccurrences.map((o) => o.event)
  }
  let selectedDateEvents = $derived.by(computeSelectedDateEvents)

  function computeSelectedDateLabel(): string {
    return formatUserDate($calendarStore.selectedDate, $dateFormatStore)
  }
  let selectedDateLabel = $derived.by(computeSelectedDateLabel)

  function computeTodayEvents(): CalendarEvent[] {
    const todayKey = formatDateKey(realToday)
    return expandEventOccurrences(visibleEvents, todayKey, todayKey).map(
      (o) => o.event
    )
  }
  let todayEvents = $derived.by(computeTodayEvents)

  function computeTodayDateLabel(): string {
    return formatUserDate(realToday, $dateFormatStore)
  }
  let todayDateLabel = $derived.by(computeTodayDateLabel)

  function computeAllAgendaEvents(): CalendarEvent[] {
    const todayKey = formatDateKey(realToday)
    const nonHoliday = visibleEvents.filter(
      (e) => e.source !== 'holiday' && !e.isHoliday
    )
    const result: CalendarEvent[] = []
    const seenGoogleSeries: Record<string, boolean> = {}

    // Sort first so deduping Google recurringEventId picks the nearest upcoming instance
    const sorted = [...nonHoliday].sort((a, b) => {
      const cmp = a.date.localeCompare(b.date)
      if (cmp !== 0) return cmp
      return (a.startTime || '').localeCompare(b.startTime || '')
    })

    for (const evt of sorted) {
      if (evt.source === 'google' && evt.recurringEventId) {
        const seriesKey = `${evt.calendarId || ''}|${evt.recurringEventId}`
        const isPast = isCalendarEventPast(evt, realToday)
        if (isPast && sorted.some((o) => o.recurringEventId === evt.recurringEventId && !isCalendarEventPast(o, realToday))) {
          continue
        }
        if (seenGoogleSeries[seriesKey]) continue
        seenGoogleSeries[seriesKey] = true
        result.push(evt)
        continue
      }

      if (evt.recurrence) {
        const nextOcc = getNextOccurrenceOnOrAfter(evt, todayKey)
        result.push(nextOcc ? { ...evt, date: nextOcc } : evt)
        continue
      }

      result.push(evt)
    }

    return result.sort((a, b) => {
      const cmpDate = a.date.localeCompare(b.date)
      if (cmpDate !== 0) return cmpDate
      return (a.startTime || '').localeCompare(b.startTime || '')
    })
  }
  let allAgendaEvents = $derived.by(computeAllAgendaEvents)

  import { groupEventsByMonth } from './calendar/calendarHelpers'

  function computeHolidayEvents(): CalendarEvent[] {
    return $calendarStore.events
      .filter((e) => e.source === 'holiday' || e.isHoliday)
      .sort((a, b) => a.date.localeCompare(b.date))
  }
  let holidayEvents = $derived.by(computeHolidayEvents)

  let filteredHolidayEvents = $derived.by(() => {
    const q = holidaySearch.trim().toLowerCase()
    const todayKey = formatDateKey(realToday)
    return holidayEvents.filter((e) => {
      if (holidayFilter === 'upcoming' && e.date < todayKey) return false
      if (!q) return true
      return (
        e.title.toLowerCase().includes(q) ||
        (e.description || '').toLowerCase().includes(q) ||
        e.date.includes(q)
      )
    })
  })

  let groupedHolidayEvents = $derived.by(() =>
    groupEventsByMonth(filteredHolidayEvents)
  )

  let availableSourceFilters = $derived.by(() => {
    const hasGoogle =
      $googleCalendarStatusStore.connected ||
      allAgendaEvents.some((e) => e.source === 'google')
    const hasIcal =
      $calendarStore.feeds.length > 0 ||
      allAgendaEvents.some((e) => e.source === 'synced')
    if (!hasGoogle && !hasIcal) return []
    const items: Array<'all' | 'local' | 'google' | 'ical'> = ['all', 'local']
    if (hasGoogle) items.push('google')
    if (hasIcal) items.push('ical')
    return items
  })

  function computeFilteredAgendaEvents(): CalendarEvent[] {
    const todayKey = formatDateKey(realToday)
    const q = agendaSearch.trim().toLowerCase()
    let base: CalendarEvent[]
    if (agendaFilter === 'today') {
      base = expandEventOccurrences(
        visibleEvents.filter((e) => e.source !== 'holiday' && !e.isHoliday),
        todayKey,
        todayKey
      ).map((o) => o.event)
    } else if (agendaFilter === 'upcoming') {
      base = allAgendaEvents.filter((e) => !isCalendarEventPast(e, realToday))
    } else {
      base = allAgendaEvents
    }
    if (sourceFilter === 'local') {
      base = base.filter((e) => e.source === 'local')
    } else if (sourceFilter === 'google') {
      base = base.filter((e) => e.source === 'google')
    } else if (sourceFilter === 'ical') {
      base = base.filter((e) => e.source === 'synced')
    }
    if (!q) return base
    return base.filter(
      (e) =>
        e.title.toLowerCase().includes(q) ||
        (e.location || '').toLowerCase().includes(q) ||
        e.date.includes(q)
    )
  }
  let filteredAgendaEvents = $derived.by(computeFilteredAgendaEvents)
  let groupedAgendaEvents = $derived.by(() =>
    groupEventsByMonth(filteredAgendaEvents)
  )

  function computePastEventsCount(): number {
    return $calendarStore.events.filter(
      (e) => e.source === 'local' && isCalendarEventPast(e)
    ).length
  }
  let pastEventsCount = $derived.by(computePastEventsCount)

  function computeNextUpcomingEvent(): CalendarEvent | null {
    const todayKey = formatDateKey(realToday)
    const expanded = expandEventOccurrences(
      visibleEvents,
      todayKey,
      addDaysToKey(todayKey, 90)
    )
    const upcoming = expanded.find((o) => !isCalendarEventPast(o.event, realToday))
    return upcoming?.event || null
  }
  let nextUpcomingEvent = $derived.by(computeNextUpcomingEvent)

  /**
   * Advances calendar view forward by one month, year, or decade depending on active mode.
   */
  function handleNext() {
    if (activeTab === 'day') {
      const nextKey = addDaysToKey($calendarStore.selectedDate, 1)
      setSelectedCalendarDate(nextKey)
      viewDate = parseDateKey(nextKey)
      return
    }
    if (activeTab === 'week') {
      const nextKey = addDaysToKey(formatDateKey(viewDate), 7)
      viewDate = parseDateKey(nextKey)
      setSelectedCalendarDate(nextKey)
      return
    }
    if (viewMode === 'month') {
      viewDate = new Date(viewYear, viewMonth + 1, 1)
    } else if (viewMode === 'year') {
      viewDate = new Date(viewYear + 1, viewMonth, 1)
    } else {
      viewDate = new Date(viewYear + 10, viewMonth, 1)
    }
  }

  function handlePrev() {
    if (activeTab === 'day') {
      const prevKey = addDaysToKey($calendarStore.selectedDate, -1)
      setSelectedCalendarDate(prevKey)
      viewDate = parseDateKey(prevKey)
      return
    }
    if (activeTab === 'week') {
      const prevKey = addDaysToKey(formatDateKey(viewDate), -7)
      viewDate = parseDateKey(prevKey)
      setSelectedCalendarDate(prevKey)
      return
    }
    if (viewMode === 'month') {
      viewDate = new Date(viewYear, viewMonth - 1, 1)
    } else if (viewMode === 'year') {
      viewDate = new Date(viewYear - 1, viewMonth, 1)
    } else {
      viewDate = new Date(viewYear - 10, viewMonth, 1)
    }
  }

  /**
   * Cycles between month view, year selector, and decade picker modes.
   */
  function cycleViewMode() {
    if (viewMode === 'month') viewMode = 'year'
    else if (viewMode === 'year') viewMode = 'decade'
    else viewMode = 'month'
  }

  /**
   * Sets the viewed month by index and switches back to day grid view.
   *
   * @param idx - Month index (0-11).
   */
  function selectMonth(idx: number) {
    viewDate = new Date(viewYear, idx, 1)
    viewMode = 'month'
  }

  /**
   * Sets the viewed year and switches view mode to month selector.
   *
   * @param yr - Four-digit year number.
   */
  function selectYear(yr: number) {
    viewDate = new Date(yr, viewMonth, 1)
    viewMode = 'year'
  }

  /**
   * Immediately returns the calendar view and selection to today's system date.
   */
  function jumpToToday() {
    const now = new Date()
    viewDate = now
    viewMode = 'month'
    setSelectedCalendarDate(formatDateKey(now))
  }

  /**
   * Updates active selection to the specified day of the current month.
   *
   * @param day - Day of month number.
   */
  function selectDate(day: number) {
    const dateStr = `${viewYear}-${String(viewMonth + 1).padStart(2, '0')}-${String(day).padStart(2, '0')}`
    setSelectedCalendarDate(dateStr)
  }

  function handleOpenCalendarPage() {
    if ($pageVisibilityStore.calendar === false) return
    if (onOpenCalendar) {
      onOpenCalendar()
    } else if (navigate) {
      navigate(CalendarPage, calendarConfig, true)
    }
  }

  /**
   * Opens the event creation modal pre-populated with the specified date.
   *
   * @param targetDate - Optional ISO date string default.
   */
  function handleOpenAddModal(
    targetDate?: string,
    startTime = '09:00',
    endTime = '10:00'
  ) {
    const dt = targetDate || $calendarStore.selectedDate
    editingEventId = null
    editingOccurrenceDate = dt
    editingSource = 'local'
    editingGoogleEventId = ''
    editingGoogleRecurringId = ''
    editingGoogleCalendarId = ''
    editingCalendarName = ''
    editingIsRecurring = false
    modalMode = 'create'
    formTargetCalendarId = 'local'
    formTitle = ''
    formDate = dt
    formEndDate = dt
    formStartTime = startTime
    formEndTime = endTime
    formIsAllDay = false
    const eventColors: CalendarEvent['color'][] = [
      'indigo',
      'emerald',
      'amber',
      'purple',
      'rose',
      'sky'
    ]
    formColor = eventColors[Math.floor(Math.random() * eventColors.length)]
    formLocation = ''
    formDescription = ''
    formRepeatPreset = 'none'
    formCustomFreq = 'weekly'
    formCustomInterval = 1
    formCustomByDay = []
    formCustomEndMode = 'never'
    formCustomUntil = ''
    formCustomCount = 10
    formReminderMinutes = $calendarDefaultReminderStore
    isModalOpen = true
  }

  function handleInspectOccurrence(occ: CalendarOccurrence) {
    inspectedEvent = occ.event
    inspectedDate = occ.date
    isPopoverOpen = true
  }

  function handleInspectEvent(event: CalendarEvent) {
    inspectedEvent = event
    inspectedDate = event.date
    isPopoverOpen = true
  }

  function hydrateRepeatForm(rule?: RecurrenceRule) {
    if (!rule) {
      formRepeatPreset = 'none'
      formCustomFreq = 'weekly'
      formCustomInterval = 1
      formCustomByDay = []
      formCustomEndMode = 'never'
      formCustomUntil = ''
      formCustomCount = 10
      return
    }
    const isWeekdays =
      rule.freq === 'weekly' &&
      rule.interval === 1 &&
      !rule.until &&
      !rule.count &&
      rule.byDay?.length === 5 &&
      ['MO', 'TU', 'WE', 'TH', 'FR'].every((d) =>
        rule.byDay!.includes(d as RecurrenceWeekday)
      )
    if (rule.interval === 1 && !rule.until && !rule.count) {
      if (rule.freq === 'daily') {
        formRepeatPreset = 'daily'
        return
      }
      if (isWeekdays) {
        formRepeatPreset = 'weekdays'
        return
      }
      if (rule.freq === 'weekly' && (!rule.byDay || rule.byDay.length <= 1)) {
        formRepeatPreset = 'weekly'
        return
      }
      if (rule.freq === 'monthly') {
        formRepeatPreset = 'monthly'
        return
      }
      if (rule.freq === 'yearly') {
        formRepeatPreset = 'yearly'
        return
      }
    }
    formRepeatPreset = 'custom'
    formCustomFreq = rule.freq
    formCustomInterval = rule.interval || 1
    formCustomByDay = rule.byDay ? [...rule.byDay] : []
    if (rule.until) {
      formCustomEndMode = 'until'
      formCustomUntil = rule.until
    } else if (rule.count) {
      formCustomEndMode = 'count'
      formCustomCount = rule.count
    } else {
      formCustomEndMode = 'never'
    }
  }

  function handleOpenEditModal(event: CalendarEvent, occDate?: string) {
    const master =
      $calendarStore.events.find((e) => e.id === event.id) || event
    isPopoverOpen = false
    editingEventId = master.id
    editingOccurrenceDate = occDate || event.date
    editingSource = master.source === 'google' ? 'google' : 'local'
    editingGoogleEventId = master.googleEventId || ''
    editingGoogleRecurringId = master.recurringEventId || ''
    editingGoogleCalendarId = master.calendarId || ''
    editingCalendarName = master.calendarSummary || ''
    editingIsRecurring = Boolean(master.recurrence || master.recurringEventId)
    modalMode = 'edit'
    formTitle = event.title
    formDate = occDate || event.date
    formEndDate = event.endDate || occDate || event.date
    formStartTime = event.startTime || '09:00'
    formEndTime = event.endTime || '10:00'
    formIsAllDay = Boolean(event.isAllDay)
    formColor = event.color
    formLocation = event.location || ''
    formDescription = event.description || ''
    formReminderMinutes =
      master.reminderMinutes !== undefined
        ? master.reminderMinutes
        : $calendarDefaultReminderStore
    hydrateRepeatForm(master.recurrence)
    isModalOpen = true
  }

  let isSavingEvent = $state(false)

  async function handleSaveEvent(scope: EditScope = 'all') {
    if (isSavingEvent) return
    const cleanTitle = formTitle.trim().slice(0, 60)
    if (!cleanTitle) return

    isSavingEvent = true
    try {
      const cleanDesc = formDescription.trim().slice(0, 300) || undefined
      const cleanLoc = formLocation.trim().slice(0, 120) || undefined
      const cleanEndDate =
        formEndDate && formEndDate > formDate ? formEndDate : undefined
      const rule = eventModalRef?.buildRuleFromForm()

      if (modalMode === 'create' && formTargetCalendarId !== 'local') {
        await createGoogleCalendarEvent(formTargetCalendarId, {
          title: cleanTitle,
          description: cleanDesc,
          date: formDate,
          endDate: cleanEndDate,
          startTime: formIsAllDay ? '' : formStartTime,
          endTime: formIsAllDay ? '' : formEndTime,
          isAllDay: formIsAllDay,
          location: cleanLoc,
          recurrence: rule,
          reminderMinutes: formReminderMinutes
        })
      } else if (modalMode === 'edit' && editingEventId && editingSource === 'google') {
        const targetId =
          scope === 'all' && editingGoogleRecurringId
            ? editingGoogleRecurringId
            : editingGoogleEventId
        await updateGoogleCalendarEvent(editingGoogleCalendarId, targetId, {
          title: cleanTitle,
          description: cleanDesc,
          date: formDate,
          endDate: cleanEndDate,
          startTime: formIsAllDay ? '' : formStartTime,
          endTime: formIsAllDay ? '' : formEndTime,
          isAllDay: formIsAllDay,
          location: cleanLoc,
          recurrence: rule,
          reminderMinutes: formReminderMinutes
        })
      } else if (modalMode === 'edit' && editingEventId) {
        const patch = {
          title: cleanTitle,
          description: cleanDesc,
          date: formDate,
          endDate: cleanEndDate,
          startTime: formIsAllDay ? '' : formStartTime,
          endTime: formIsAllDay ? '' : formEndTime,
          isAllDay: formIsAllDay,
          color: formColor,
          location: cleanLoc,
          recurrence: rule,
          reminderMinutes: formReminderMinutes
        }
        if (editingIsRecurring && scope === 'single') {
          updateEventOccurrence(editingEventId, editingOccurrenceDate, {
            title: cleanTitle,
            description: cleanDesc,
            startTime: formIsAllDay ? '' : formStartTime,
            endTime: formIsAllDay ? '' : formEndTime,
            isAllDay: formIsAllDay,
            color: formColor,
            location: cleanLoc
          })
        } else if (editingIsRecurring && scope === 'following') {
          splitRecurringSeries(editingEventId, editingOccurrenceDate, patch)
        } else {
          updateCalendarEvent(editingEventId, patch)
        }
      } else {
        addCalendarEvent({
          title: cleanTitle,
          description: cleanDesc,
          date: formDate,
          endDate: cleanEndDate,
          startTime: formIsAllDay ? '' : formStartTime,
          endTime: formIsAllDay ? '' : formEndTime,
          isAllDay: formIsAllDay,
          color: formColor,
          location: cleanLoc,
          source: 'local',
          recurrence: rule,
          reminderMinutes: formReminderMinutes
        })
      }
      formTitle = ''
      isModalOpen = false
      editingEventId = null
    } catch (err) {
      calendarStore.update((s) => ({
        ...s,
        lastSyncError:
          err instanceof Error ? err.message : 'Failed to save event'
      }))
    } finally {
      setTimeout(() => {
        isSavingEvent = false
      }, 300)
    }
  }

  async function handleDeleteEditingEvent(scope: EditScope = 'all') {
    if (!editingEventId) return
    try {
      if (editingSource === 'google') {
        const targetId =
          scope === 'all' && editingGoogleRecurringId
            ? editingGoogleRecurringId
            : editingGoogleEventId
        await deleteGoogleCalendarEvent(editingGoogleCalendarId, targetId)
      } else if (editingIsRecurring && scope === 'single') {
        deleteEventOccurrence(editingEventId, editingOccurrenceDate)
      } else if (editingIsRecurring && scope === 'following') {
        deleteSeriesFromDate(editingEventId, editingOccurrenceDate)
      } else {
        deleteCalendarEvent(editingEventId)
      }
      isModalOpen = false
      editingEventId = null
    } catch (err) {
      calendarStore.update((s) => ({
        ...s,
        lastSyncError:
          err instanceof Error ? err.message : 'Failed to delete event'
      }))
    }
  }

  function handlePendingCalendarAction() {
    if (variant === 'page' && $calendarPendingActionStore) {
      const pending = $calendarPendingActionStore
      calendarPendingActionStore.set(null)
      if (pending.action === 'add') {
        handleOpenAddModal(pending.date)
      }
    }
  }
  $effect(handlePendingCalendarAction)

  function handlePopoverDelete(event: CalendarEvent, occDate: string) {
    isPopoverOpen = false
    handleOpenEditModal(event, occDate)
  }
</script>

<svelte:window onkeydown={handleCalendarKeydown} />

<div
  data-vinta="calendar"
  class="calendar-container"
  class:expanded
  class:minimal={!expanded}
  class:page-mode={variant === 'page'}
>
  {#if !expanded}
    <!-- MINIMAL VIEWS -->
    {#if variant === 'page'}
      <div class="minimal-calendar-pill">
        <div class="pill-date-badge">
          <CalendarIcon size={14} />
          <span>{formatUserDate(new Date(), $dateFormatStore)}</span>
        </div>

        <div class="pill-event-marquee">
          {#if nextUpcomingEvent}
            <span class="pill-event-dot {nextUpcomingEvent.color}"></span>
            {#if nextUpcomingEvent.startTime}
              <span class="pill-time-tag">{nextUpcomingEvent.startTime}</span>
            {/if}
            <span class="pill-title-tag">{nextUpcomingEvent.title}</span>
          {:else}
            <span class="pill-time-tag">{$tStore('calendar.no_events_today_short')}</span>
          {/if}
        </div>
      </div>
    {:else}
      <span class="minimal-date">
        {formatUserDate(realToday, $dateFormatStore)}
      </span>
    {/if}
  {:else}
    <!-- EXPANDED VIEWS -->
    {#if variant === 'page'}
      <!-- Standardized Page Header with Month Nav + Centered View Tabs -->
      <PageHeader>
        {#snippet leading()}
          {#if activeTab === 'month' || activeTab === 'week' || activeTab === 'day'}
            <div class="month-nav-left">
              <button
                type="button"
                class="header-title-btn"
                onclick={() => activeTab === 'month' && cycleViewMode()}
              >
                {#if activeTab === 'day'}
                  <span class="header-month-name">
                    {parseDateKey($calendarStore.selectedDate).toLocaleDateString(
                      undefined,
                      { month: 'short', day: 'numeric' }
                    )}
                  </span>
                {:else if viewMode === 'month'}
                  <span class="header-month-name">
                    {viewDate.toLocaleDateString(undefined, {
                      month: 'short'
                    })}
                  </span>
                  <span class="header-year-num">{viewYear}</span>
                {:else}
                  <span class="header-month-name">{headerTitle}</span>
                {/if}
                {#if activeTab === 'month'}
                  <ChevronDown size={14} class="header-chevron" />
                {/if}
              </button>
            </div>
          {/if}
        {/snippet}
        {#snippet center()}
          <HorizontalTabSelection
            tabs={calendarTabs}
            bind:value={activeTab}
            ariaLabel={$tStore('calendar.views_aria')}
          />
        {/snippet}
        {#snippet actions()}
          {#if activeTab === 'month' || activeTab === 'week' || activeTab === 'day'}
            <div class="month-nav-right">
              <button type="button" class="today-btn" onclick={jumpToToday}>
                {$tStore('common.today')}
              </button>

              <div class="month-stepper-pills">
                <button
                  type="button"
                  class="icon-nav-btn"
                  onclick={handlePrev}
                  aria-label={$tStore('common.previous')}
                  use:islandTooltip={$tStore('common.previous')}
                >
                  <ChevronLeft size={14} />
                </button>
                <button
                  type="button"
                  class="icon-nav-btn"
                  onclick={handleNext}
                  aria-label={$tStore('common.next')}
                  use:islandTooltip={$tStore('common.next')}
                >
                  <ChevronRight size={14} />
                </button>
              </div>
            </div>
          {/if}
          {#if $googleCalendarStatusStore.connected}
            <HeaderActionButton
              variant="ghost"
              disabled={$calendarStore.isSyncing}
              onclick={() => void syncGoogleCalendar()}
              ariaLabel={$tStore('calendar.sync_now')}
              tooltip={{
                text: $tStore('calendar.sync_now'),
                position: 'bottom'
              }}
            >
              <RefreshCw
                size={16}
                class={$calendarStore.isSyncing ? 'calendar-sync-spinning' : ''}
              />
            </HeaderActionButton>
          {/if}
          <HeaderActionButton
            variant="ghost"
            onclick={() => (showSourcesDrawer = true)}
            ariaLabel={$tStore('calendar.sources_title')}
            tooltip={{
              text: $tStore('calendar.sources_title'),
              position: 'bottom'
            }}
          >
            <SlidersHorizontal size={16} />
          </HeaderActionButton>
        {/snippet}
      </PageHeader>

      <BentoCard variant="bento" class="calendar-card variant-page">
        {#key activeTab}
          <div class="calendar-tab-transition">
            {#if activeTab === 'agenda'}
              <!-- FULL AGENDA STREAM TAB -->
              <div class="agenda-tab-view">
                <div class="agenda-toolbar-row">
                  <HorizontalTabSelection
                    tabs={agendaFilterTabs}
                    bind:value={agendaFilter}
                    colorVariant="primary"
                    ariaLabel="Filter agenda events"
                  />

                  <div class="agenda-toolbar-actions">
                    <SearchInput
                      bind:value={agendaSearch}
                      placeholder={$tStore('calendar.search_events')}
                      size="sm"
                      collapsible={true}
                      shortcutHint="Ctrl+F"
                      maxWidth="170px"
                    />

                    {#if availableSourceFilters.length > 0 || pastEventsCount > 0}
                      <button
                        type="button"
                        class="agenda-view-toggle-btn"
                        class:is-active={agendaFiltersOpen ||
                          sourceFilter !== 'all'}
                        onclick={() =>
                          (agendaFiltersOpen = !agendaFiltersOpen)}
                        aria-expanded={agendaFiltersOpen}
                        aria-label={$tStore('calendar.sources_title')}
                        use:islandTooltip={$tStore('calendar.sources_title')}
                      >
                        <ListFilter size={14} />
                      </button>
                    {/if}

                    <button
                      type="button"
                      class="agenda-view-toggle-btn"
                      onclick={toggleAgendaViewMode}
                      aria-label={agendaViewMode === 'grid'
                        ? $tStore('common.list_view')
                        : $tStore('common.grid_view')}
                      use:islandTooltip={agendaViewMode === 'grid'
                        ? $tStore('common.list_view')
                        : $tStore('common.grid_view')}
                    >
                      {#if agendaViewMode === 'grid'}
                        <List size={14} />
                      {:else}
                        <LayoutGrid size={14} />
                      {/if}
                    </button>

                    <button
                      type="button"
                      class="agenda-primary-add-btn is-icon"
                      onclick={() => handleOpenAddModal()}
                      aria-label={$tStore('calendar.add_event')}
                      use:islandTooltip={$tStore('calendar.add_event')}
                    >
                      <Plus size={14} />
                    </button>
                  </div>
                </div>

                {#if agendaFiltersOpen && (availableSourceFilters.length > 0 || pastEventsCount > 0)}
                  <div class="agenda-secondary-filters">
                    {#if availableSourceFilters.length > 0}
                      <div class="agenda-source-pills">
                        {#each availableSourceFilters as src (src)}
                          <button
                            type="button"
                            class="agenda-source-pill"
                            class:active={sourceFilter === src}
                            onclick={() => (sourceFilter = src)}
                          >
                            {$tStore(`calendar.src_${src}`)}
                          </button>
                        {/each}
                      </div>
                    {/if}
                    {#if pastEventsCount > 0}
                      <button
                        type="button"
                        class="agenda-clear-past-btn"
                        onclick={() => discardPastCalendarEvents()}
                        use:islandTooltip={{
                          text: $tStore('calendar.clear_past_tooltip', {
                            count: pastEventsCount,
                            unit: pastEventsCount === 1 ? 'event' : 'events'
                          })
                        }}
                        aria-label={$tStore('calendar.clear_past', {
                          count: pastEventsCount
                        })}
                      >
                        <Trash2 size={12} />
                        <span>
                          {$tStore('calendar.clear_past', {
                            count: pastEventsCount
                          })}
                        </span>
                      </button>
                    {/if}
                  </div>
                {/if}

                <ScrollView class="calendar-agenda-scroll-view">
                  {#if groupedAgendaEvents.length === 0}
                    <div class="agenda-empty-state">
                      <CalendarDays size={26} />
                      <span>{$tStore('calendar.no_matching_events')}</span>
                    </div>
                  {:else}
                    <div class="agenda-stream-list">
                      {#each groupedAgendaEvents as group (group.key)}
                        <div class="agenda-month-group">
                          <div class="agenda-month-header">
                            <span>{group.label}</span>
                            <span class="agenda-month-count">
                              {group.items.length}
                            </span>
                          </div>
                          <div
                            class="agenda-group-items"
                            class:is-grid={agendaViewMode === 'grid'}
                          >
                            {#each group.items as event, idx (`${event.id}-${event.date}-${idx}`)}
                              <div
                                class="agenda-item-wrap"
                                class:is-past={isCalendarEventPast(event)}
                              >
                                <AgendaEventCard
                                  {event}
                                  variant="detailed"
                                  onInspect={handleInspectEvent}
                                  onEdit={handleOpenEditModal}
                                  onDelete={deleteCalendarEvent}
                                />
                              </div>
                            {/each}
                          </div>
                        </div>
                      {/each}
                    </div>
                  {/if}
                </ScrollView>
              </div>
            {:else if activeTab === 'holidays'}
              <!-- PUBLIC HOLIDAYS TAB -->
              <div class="agenda-tab-view">
                <div class="agenda-toolbar-row">
                  <HorizontalTabSelection
                    tabs={holidayFilterTabs}
                    bind:value={holidayFilter}
                    colorVariant="primary"
                    ariaLabel={$tStore('calendar.holidays_tab')}
                  />
                  <div class="holidays-tab-meta">
                    <SearchInput
                      bind:value={holidaySearch}
                      placeholder={$tStore('calendar.search_holidays')}
                      size="sm"
                      collapsible={true}
                      shortcutHint="Ctrl+F"
                      maxWidth="170px"
                    />
                    <button
                      type="button"
                      class="agenda-view-toggle-btn"
                      onclick={toggleAgendaViewMode}
                      aria-label={agendaViewMode === 'grid'
                        ? $tStore('common.list_view')
                        : $tStore('common.grid_view')}
                      use:islandTooltip={agendaViewMode === 'grid'
                        ? $tStore('common.list_view')
                        : $tStore('common.grid_view')}
                    >
                      {#if agendaViewMode === 'grid'}
                        <List size={14} />
                      {:else}
                        <LayoutGrid size={14} />
                      {/if}
                    </button>
                    <Flag size={14} />
                    <span>{$holidayCountryStore}</span>
                    <span class="holidays-count-pill">
                      {filteredHolidayEvents.length}
                    </span>
                  </div>
                </div>

                <ScrollView class="calendar-agenda-scroll-view">
                  {#if groupedHolidayEvents.length === 0}
                    <div class="agenda-empty-state">
                      <Flag size={26} />
                      <span>{$tStore('calendar.no_holidays')}</span>
                    </div>
                  {:else}
                    <div class="agenda-stream-list">
                      {#each groupedHolidayEvents as group (group.key)}
                        <div class="agenda-month-group">
                          <div class="agenda-month-header">
                            <span>{group.label}</span>
                            <span class="agenda-month-count">
                              {group.items.length}
                            </span>
                          </div>
                          <div
                            class="agenda-group-items"
                            class:is-grid={agendaViewMode === 'grid'}
                          >
                            {#each group.items as event (event.id)}
                              <div
                                class="agenda-item-wrap"
                                class:is-past={event.date <
                                  formatDateKey(realToday)}
                              >
                                <AgendaEventCard
                                  {event}
                                  variant="detailed"
                                  onInspect={handleInspectEvent}
                                />
                              </div>
                            {/each}
                          </div>
                        </div>
                      {/each}
                    </div>
                  {/if}
                </ScrollView>
              </div>
            {:else if activeTab === 'day'}
              <CalendarTimeGrid
                dateKeys={[$calendarStore.selectedDate]}
                occurrences={dayOccurrences}
                {realToday}
                selectedDate={$calendarStore.selectedDate}
                onSelectDateKey={(k) => {
                  setSelectedCalendarDate(k)
                  viewDate = parseDateKey(k)
                }}
                onSelectEvent={handleInspectOccurrence}
                onSlotClick={(dateKey, start, end) =>
                  handleOpenAddModal(dateKey, start, end)}
              />
            {:else if activeTab === 'week'}
              <CalendarTimeGrid
                dateKeys={weekDateKeys}
                occurrences={weekOccurrences}
                {realToday}
                selectedDate={$calendarStore.selectedDate}
                showWorkWeekToggle={true}
                {workWeekOnly}
                onToggleWorkWeek={() => (workWeekOnly = !workWeekOnly)}
                onSelectDateKey={(k) => {
                  setSelectedCalendarDate(k)
                  viewDate = parseDateKey(k)
                }}
                onSelectEvent={handleInspectOccurrence}
                onSlotClick={(dateKey, start, end) =>
                  handleOpenAddModal(dateKey, start, end)}
              />
            {:else}
              {@render monthGridView()}
            {/if}
          </div>
        {/key}
      </BentoCard>
    {:else}
      <BentoCard
        variant="bento"
        class="calendar-card widget-mode home-agenda-only"
      >
        <div class="agenda-tray-header home-agenda-header">
          <div class="agenda-tray-title">
            <CalendarDays size={14} />
            <span>{todayDateLabel}</span>
            {#if todayEvents.length > 0}
              <span class="agenda-tray-subtitle">
                • {$tStore(
                  todayEvents.length === 1
                    ? 'calendar.event_single'
                    : 'calendar.event_plural',
                  { count: todayEvents.length }
                )}
              </span>
            {/if}
          </div>
          <div class="agenda-tray-actions">
            <button
              type="button"
              class="tray-add-btn"
              onclick={() => handleOpenAddModal(formatDateKey(realToday))}
            >
              <Plus size={12} />
              <span>{$tStore('calendar.add_event')}</span>
            </button>
            {#if showGoToCalendar && $pageVisibilityStore.calendar !== false}
              <ActionCapsule
                label={$tStore('calendar.title')}
                onclick={handleOpenCalendarPage}
                tooltip={$tStore('calendar.open_full')}
              />
            {/if}
          </div>
        </div>

        <div class="calendar-tray-scroll-container home-agenda-list-wrap">
          {#if todayEvents.length === 0}
            <AgendaEventCard isEmpty={true} />
          {:else}
            <ScrollView class="calendar-tray-scroll-view">
              <div class="agenda-tray-list">
                {#each todayEvents as event (event.id)}
                  <AgendaEventCard
                    {event}
                    variant="compact"
                    onEdit={handleOpenEditModal}
                    onDelete={deleteCalendarEvent}
                  />
                {/each}
              </div>
            </ScrollView>
          {/if}
        </div>
      </BentoCard>
    {/if}

    {#snippet monthGridView()}
      <CalendarGrid
        {variant}
        {viewMode}
        {viewDate}
        {viewYear}
        {viewMonth}
        {realToday}
        {headerTitle}
        {weekDays}
        {blanks}
        {daysArray}
        {isCurrentMonth}
        {monthNames}
        {decadeYears}
        selectedDate={$calendarStore.selectedDate}
        {selectedDateLabel}
        {selectedDateEvents}
        {monthOccurrences}
        {showGoToCalendar}
        isCalendarPageVisible={$pageVisibilityStore.calendar !== false}
        onCycleViewMode={cycleViewMode}
        onJumpToToday={jumpToToday}
        onPrev={handlePrev}
        onNext={handleNext}
        onOpenCalendarPage={handleOpenCalendarPage}
        onSelectDate={selectDate}
        onSelectMonth={selectMonth}
        onSelectYear={selectYear}
        onViewAgenda={() => (activeTab = 'agenda')}
        onAddEvent={handleOpenAddModal}
        onInspectEvent={handleInspectOccurrence}
        onEditEvent={handleOpenEditModal}
        onDeleteEvent={deleteCalendarEvent}
      />
    {/snippet}

    <!-- EVENT DETAIL POPOVER -->
    <CalendarEventPopover
      isOpen={isPopoverOpen}
      event={inspectedEvent}
      occurrenceDate={inspectedDate}
      {canWriteGoogle}
      onClose={() => (isPopoverOpen = false)}
      onEdit={handleOpenEditModal}
      onDelete={handlePopoverDelete}
    />

    <!-- EVENT CREATION / EDITING MODAL (Unified via CalendarEventModal) -->
    <CalendarEventModal
      bind:this={eventModalRef}
      bind:isOpen={isModalOpen}
      {modalMode}
      {editingSource}
      {editingCalendarName}
      {editingIsRecurring}
      {writableGoogleCalendars}
      bind:formTargetCalendarId
      bind:formTitle
      bind:formDate
      bind:formEndDate
      bind:formIsAllDay
      bind:formStartTime
      bind:formEndTime
      bind:formColor
      bind:formLocation
      bind:formDescription
      bind:formRepeatPreset
      bind:formCustomFreq
      bind:formCustomInterval
      bind:formCustomByDay
      bind:formCustomEndMode
      bind:formCustomUntil
      bind:formCustomCount
      bind:formReminderMinutes
      onSave={handleSaveEvent}
      onDelete={handleDeleteEditingEvent}
    />
  {/if}

  {#if showSourcesDrawer}
    <DrawerPanel
      variant="overlay"
      title={$tStore('calendar.sources_title')}
      onClose={() => (showSourcesDrawer = false)}
    >
      <ScrollView class="sources-scroll-area">
        <div class="sources-drawer-body">
          <BentoCard variant="bento" class="sources-card">
            <h4 class="sources-heading">
              {$tStore('calendar.holidays_heading')}
            </h4>
            <div class="sources-toggle-row">
              <span class="sources-toggle-text">
                {$tStore('calendar.show_holidays')}
              </span>
              <ToggleSwitch
                checked={$holidaySourceStore !== 'off'}
                ariaLabel={$tStore('calendar.show_holidays')}
                onchange={(checked) => {
                  $holidaySourceStore = checked ? 'auto' : 'off'
                  void syncPublicHolidays()
                  if ($googleCalendarStatusStore.connected) {
                    void syncGoogleCalendar()
                  }
                }}
              />
            </div>
            {#if $holidaySourceStore !== 'off'}
              <div class="sources-field">
                <span class="sources-label">
                  {$tStore('calendar.holiday_country_label')}
                </span>
                <CustomSelect
                  options={countryOptions}
                  value={$holidayCountryStore}
                  searchable={true}
                  fullWidth={true}
                  onChange={(val) => {
                    $holidayCountryStore = val
                    void syncPublicHolidays(new Date().getFullYear(), val)
                  }}
                />
              </div>
            {/if}
          </BentoCard>

          <BentoCard variant="bento" class="sources-card">
            <h4 class="sources-heading">
              {$tStore('calendar.first_day_label')}
            </h4>
            <div class="sources-btn-row">
              <button
                type="button"
                class="sources-btn"
                class:primary={$calendarFirstDayStore === 'sunday'}
                onclick={() => ($calendarFirstDayStore = 'sunday')}
              >
                {$tStore('calendar.first_day_sunday')}
              </button>
              <button
                type="button"
                class="sources-btn"
                class:primary={$calendarFirstDayStore === 'monday'}
                onclick={() => ($calendarFirstDayStore = 'monday')}
              >
                {$tStore('calendar.first_day_monday')}
              </button>
            </div>
          </BentoCard>

          {#if $googleCalendarStatusStore.connected}
            <BentoCard variant="bento" class="sources-card">
              <div class="sources-heading-row">
                <h4 class="sources-heading">
                  {$tStore('calendar.google_heading')}
                </h4>
                <span class="sources-badge">
                  {$googleCalendarStatusStore.email || 'Connected'}
                </span>
              </div>
              <div class="sources-status-row">
                <span class="sources-access-pill" class:writable={canWriteGoogle}>
                  {canWriteGoogle
                    ? $tStore('calendar.google_write_enabled')
                    : $tStore('calendar.google_read_only')}
                </span>
              </div>
              {#if !canWriteGoogle}
                <button
                  type="button"
                  class="sources-btn primary"
                  disabled={$calendarStore.isSyncing}
                  onclick={() => void connectGoogleCalendar()}
                >
                  <span>{$tStore('calendar.google_reconnect_write')}</span>
                </button>
              {/if}
              {#if $googleCalendarsStore.length > 0}
                <div class="sources-feed-list">
                  {#each $googleCalendarsStore as cal (cal.id)}
                    <div class="sources-feed-item">
                      <span class="sources-feed-name">
                        {cal.summary}
                      </span>
                      <ToggleSwitch
                        checked={!$hiddenGoogleCalendarIdsStore.includes(cal.id)}
                        ariaLabel={cal.summary}
                        onchange={() => toggleGoogleCalendarVisibility(cal.id)}
                      />
                    </div>
                  {/each}
                </div>
              {/if}
              <div class="sources-btn-row">
                <button
                  type="button"
                  class="sources-btn primary"
                  disabled={$calendarStore.isSyncing}
                  onclick={() => void syncGoogleCalendar()}
                >
                  <RefreshCw size={12} />
                  <span>{$tStore('calendar.sync_now')}</span>
                </button>
                <button
                  type="button"
                  class="sources-btn danger"
                  onclick={() => void disconnectGoogleCalendar()}
                >
                  <span>{$tStore('common.disconnect')}</span>
                </button>
              </div>
            </BentoCard>
          {/if}

          <BentoCard variant="bento" class="sources-card">
            <div class="sources-heading-row">
              <h4 class="sources-heading">
                {$tStore('calendar.ical_heading')}
              </h4>
              {#if $calendarStore.feeds.length > 0}
                <button
                  type="button"
                  class="sources-link-btn"
                  disabled={$calendarStore.isSyncing}
                  onclick={() => void syncAllCalendarFeeds()}
                >
                  <RefreshCw size={12} />
                  <span>{$tStore('calendar.sync_now')}</span>
                </button>
              {/if}
            </div>
            <div class="sources-feed-form">
              <div class="sources-field">
                <label class="sources-label" for="ical-feed-name">
                  {$tStore('calendar.feed_name_label')}
                </label>
                <input
                  id="ical-feed-name"
                  type="text"
                  class="sources-input"
                  placeholder={$tStore('calendar.feed_name_placeholder')}
                  bind:value={feedName}
                />
              </div>
              <div class="sources-field">
                <label class="sources-label" for="ical-feed-url">
                  {$tStore('calendar.feed_url_label')}
                </label>
                <input
                  id="ical-feed-url"
                  type="url"
                  class="sources-input"
                  placeholder={$tStore('calendar.feed_url_placeholder')}
                  bind:value={feedUrl}
                />
              </div>
              <button
                type="button"
                class="sources-btn"
                disabled={!feedName.trim() || !feedUrl.trim()}
                onclick={() => {
                  addCalendarFeed(feedName.trim(), feedUrl.trim())
                  feedName = ''
                  feedUrl = ''
                  void syncAllCalendarFeeds()
                }}
              >
                <Plus size={12} />
                <span>{$tStore('calendar.add_feed')}</span>
              </button>
            </div>

            {#if $calendarStore.feeds.length > 0}
              <div class="sources-feed-list">
                {#each $calendarStore.feeds as feed (feed.id)}
                  <div class="sources-feed-item">
                    <span
                      class="sources-feed-name"
                      use:islandTooltip={feed.url}
                    >
                      {feed.name}
                    </span>
                    <button
                      type="button"
                      class="sources-icon-del"
                      aria-label={$tStore('common.delete')}
                      onclick={() => removeCalendarFeed(feed.id)}
                    >
                      <Trash2 size={12} />
                    </button>
                  </div>
                {/each}
              </div>
            {/if}
          </BentoCard>
        </div>
      </ScrollView>
    </DrawerPanel>
  {/if}
</div>

<style src="./styles/Calendar.css"></style>
