import { createRootRoute, Outlet } from '@tanstack/react-router'
import { TanStackRouterDevtools } from '@tanstack/router-devtools'
import { AUTH_METHOD } from '../config/auth'
import { UserMenu } from '../components/UserMenu'
import { AutheliaUserMenu } from '../components/AutheliaUserMenu'
import { AdminShell } from '../components/AdminShell'

const UserMenuComponent = AUTH_METHOD === 'authelia-http' ? AutheliaUserMenu : UserMenu;

export const Route = createRootRoute({
  component: () => (
    <AdminShell userMenu={<UserMenuComponent />}>
      <Outlet />
      <TanStackRouterDevtools />
    </AdminShell>
  ),
})
