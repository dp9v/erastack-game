import { useTranslation } from 'react-i18next'
import type { PlayerState } from '../api'
import type { Act } from '../useRoom'

/** Gives a connected player control of the room. */
export function HandOver({ player, act }: { player: PlayerState; act: Act }) {
  const { t } = useTranslation()
  if (!player.connected) return null
  return (
    <button
      className="link"
      onClick={() => confirm(t('room.makeHostSure', { name: player.name })) && act({ type: 'handover', playerId: player.id })}
    >
      {t('room.makeHost')}
    </button>
  )
}
