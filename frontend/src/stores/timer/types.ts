/**
 * @fileoverview Shared types for countdown timer, stopwatch, focus timer, and alarms.
 */

export type TimerAppTab = 'timer' | 'stopwatch' | 'focus' | 'alarms'

export type FocusPhase = 'focus' | 'shortBreak' | 'longBreak'

export type AlarmRepeat = 'once' | 'daily' | 'weekdays' | 'custom'

export interface AlarmItem {
  id: string
  time: string // HH:MM 24h
  label: string
  enabled: boolean
  repeat: AlarmRepeat
  days: number[] // 0 = Sun, 1 = Mon, ..., 6 = Sat
  lastTriggeredDate?: string
}

export interface FocusTimerSettings {
  focusDuration: number
  shortBreakDuration: number
  longBreakDuration: number
  longBreakInterval: number
  soundEnabled: boolean
  autoStartBreaks: boolean
  autoStartFocus: boolean
  focusDeckId?: string | null
}

export interface LapRecord {
  id: number
  lapTimeMs: number
  overallTimeMs: number
}

export interface RingingAlarm {
  id: string
  alarmId: string
  time: string // Stored HH:MM 24h
  label: string
  repeat: AlarmRepeat
  days: number[]
  triggeredAt: number // epoch ms
}

export interface SnoozedAlarm {
  id: string
  alarmId: string
  time: string
  label: string
  repeat: AlarmRepeat
  days: number[]
  snoozeUntil: number // epoch ms
}

export interface TimerAppState {
  activeTab: TimerAppTab

  // Timer countdown
  timer: {
    remainingSeconds: number
    totalDurationSeconds: number
    isRunning: boolean
  }

  // Stopwatch
  stopwatch: {
    elapsedMs: number
    isRunning: boolean
    laps: LapRecord[]
  }

  // Focus / Pomodoro
  focus: {
    phase: FocusPhase
    isRunning: boolean
    timeRemaining: number
    totalDuration: number
    currentCycle: number
    completedSessions: number
    settings: FocusTimerSettings
  }

  // Alarms / Reminders
  alarms: AlarmItem[]
  ringingAlarm: RingingAlarm | null
  queuedRingingAlarms: RingingAlarm[]
  snoozedAlarms: SnoozedAlarm[]
}
