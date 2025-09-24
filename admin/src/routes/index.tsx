import { createFileRoute } from '@tanstack/react-router'
import { Grid, Column, Tile, Tag, SkeletonText } from '@carbon/react'
import { UserAvatarFilledAlt, Notification, Settings } from '@carbon/icons-react'
import { AUTH_METHOD } from '../config/auth'
import { useAuthContext } from '../context/AuthContext'
import { useAutheliaAuthContext } from '../context/AutheliaAuthContext'
import type { User as BackendUser } from '../lib/auth'
import type { AutheliaUser } from '../lib/autheliaAuth'

type CombinedUser = BackendUser | AutheliaUser

interface ActiveAuth {
  user: CombinedUser | null
  isAdmin: boolean
  loading: boolean
}

const useActiveAuth: () => ActiveAuth =
  AUTH_METHOD === 'authelia-http'
    ? () => {
        const ctx = useAutheliaAuthContext()
        return {
          user: ctx.user as CombinedUser | null,
          isAdmin: ctx.isAdmin,
          loading: ctx.loading,
        }
      }
    : () => {
        const ctx = useAuthContext()
        return {
          user: ctx.user as CombinedUser | null,
          isAdmin: ctx.isAdmin,
          loading: ctx.loading,
        }
      }

function isBackendUser(user: CombinedUser): user is BackendUser {
  return (user as BackendUser).email !== undefined
}

export const Route = createFileRoute('/')({
  component: Index,
})

function Index() {
  const { user, isAdmin, loading } = useActiveAuth()

  if (loading && !user) {
    return (
      <div className="dashboard__loading">
        <SkeletonText heading />
        <SkeletonText paragraph width="60%" />
      </div>
    )
  }

  if (!user) {
    return null
  }

  const displayName = user.name || user.username
  const email = isBackendUser(user) ? user.email : (user.emails?.[0] ?? 'not provided')
  const lastSignIn = isBackendUser(user)
    ? new Date(user.login_at).toLocaleString()
    : 'Managed by identity provider'

  return (
    <Grid className="dashboard" fullWidth>
      <Column lg={12} md={8} sm={4}>
        <Tile className="dashboard__hero">
          <div className="dashboard__hero-header">
            <div className="dashboard__avatar">
              <UserAvatarFilledAlt size={32} />
            </div>
            <div>
              <h1 className="dashboard__title">Welcome back, {displayName}</h1>
              <p className="dashboard__subtitle">You are logged in as {user.username}</p>
            </div>
            <div className="dashboard__tags">
              <Tag type={isAdmin ? 'green' : 'blue'}>{isAdmin ? 'Administrator' : 'Standard access'}</Tag>
              <Tag type="cool-gray">{email}</Tag>
            </div>
          </div>
          <div className="dashboard__meta">
            <div>
              <p className="dashboard__meta-label">Last sign-in</p>
              <p className="dashboard__meta-value">{lastSignIn}</p>
            </div>
            <div>
              <p className="dashboard__meta-label">Groups</p>
              <p className="dashboard__meta-value">{user.groups.length ? user.groups.join(', ') : '—'}</p>
            </div>
          </div>
        </Tile>
      </Column>

      <Column lg={8} md={4} sm={4}>
        <Tile className="dashboard__tile">
          <div className="dashboard__tile-header">
            <Notification size={24} />
            <h2>Activity timeline</h2>
          </div>
          <p className="dashboard__empty">No recent activity to display yet.</p>
        </Tile>
      </Column>

      <Column lg={8} md={4} sm={4}>
        <Tile className="dashboard__tile">
          <div className="dashboard__tile-header">
            <Settings size={24} />
            <h2>Shortcuts</h2>
          </div>
          <p className="dashboard__empty">Dashboard actions will appear here once modules are connected.</p>
        </Tile>
      </Column>
    </Grid>
  )
}
