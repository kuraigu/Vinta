import assert from 'node:assert/strict'
import { describe, it } from 'node:test'
// @ts-expect-error Node native type-stripping requires the .ts extension at runtime
import { createNotificationBurstShield } from './notificationBurstShield.ts'

describe('createNotificationBurstShield', () => {
  it('trips per-app shield after 5 notifications within 8s and emits a single justTripped transition', () => {
    const shield = createNotificationBurstShield()
    const base = 1_000_000

    for (let i = 0; i < 5; i++) {
      const res = shield.evaluate('Discord', base + i * 500)
      assert.equal(res.shielded, false)
      assert.equal(res.justTripped, false)
      assert.equal(res.burstCount, i + 1)
    }

    const sixth = shield.evaluate('discord', base + 2500)
    assert.equal(sixth.shielded, true)
    assert.equal(sixth.justTripped, true)
    assert.equal(sixth.burstCount, 6)

    const seventh = shield.evaluate('  DISCORD  ', base + 3000)
    assert.equal(seventh.shielded, true)
    assert.equal(seventh.justTripped, false)
    assert.equal(seventh.burstCount, 7)
  })

  it('isolates quiet apps while a noisy app is shielded', () => {
    const shield = createNotificationBurstShield()
    const base = 2_000_000

    for (let i = 0; i < 6; i++) {
      shield.evaluate('Discord', base + i * 200)
    }

    const quiet = shield.evaluate('Calendar', base + 1500)
    assert.equal(quiet.shielded, false)
    assert.equal(quiet.justTripped, false)
    assert.equal(quiet.burstCount, 1)

    const noisyAgain = shield.evaluate('Discord', base + 1600)
    assert.equal(noisyAgain.shielded, true)
    assert.equal(noisyAgain.justTripped, false)
  })

  it('re-arms after the 10s cooldown window expires', () => {
    const shield = createNotificationBurstShield()
    const base = 3_000_000

    for (let i = 0; i < 6; i++) {
      shield.evaluate('Slack', base + i * 100)
    }
    const tripTime = base + 500

    const stillCooling = shield.evaluate('Slack', tripTime + 9_999)
    assert.equal(stillCooling.shielded, true)
    assert.equal(stillCooling.justTripped, false)

    // The notification at tripTime + 9_999 extended cooldown by 10s
    const afterExtendedCooldown = shield.evaluate(
      'Slack',
      tripTime + 9_999 + 10_000
    )
    assert.equal(afterExtendedCooldown.shielded, false)
    assert.equal(afterExtendedCooldown.justTripped, false)
    assert.equal(afterExtendedCooldown.burstCount, 1)
  })

  it('trips global flood shield after >8 notifications across mixed apps in 8s', () => {
    const shield = createNotificationBurstShield()
    const base = 4_000_000
    const apps = ['Mail', 'Teams', 'Slack', 'Discord']

    for (let i = 0; i < 8; i++) {
      const res = shield.evaluate(apps[i % apps.length], base + i * 400)
      assert.equal(res.shielded, false)
      assert.equal(res.justTripped, false)
    }

    const ninth = shield.evaluate('Telegram', base + 3500)
    assert.equal(ninth.shielded, true)
    assert.equal(ninth.justTripped, true)

    const tenth = shield.evaluate('Calendar', base + 4000)
    assert.equal(tenth.shielded, true)
    assert.equal(tenth.justTripped, false)
  })

  it('clears per-app and global state on reset()', () => {
    const shield = createNotificationBurstShield()
    const base = 5_000_000

    for (let i = 0; i < 9; i++) {
      shield.evaluate('Discord', base + i * 100)
    }
    const tripped = shield.evaluate('Discord', base + 1000)
    assert.equal(tripped.shielded, true)

    shield.reset()

    const afterReset = shield.evaluate('Discord', base + 1100)
    assert.equal(afterReset.shielded, false)
    assert.equal(afterReset.justTripped, false)
    assert.equal(afterReset.burstCount, 1)
  })
})
