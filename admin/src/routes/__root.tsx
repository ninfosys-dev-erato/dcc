import { createRootRoute, Outlet } from '@tanstack/react-router'
import { TanStackRouterDevtools } from '@tanstack/router-devtools'
import { 
  Header, 
  HeaderName,
  HeaderGlobalBar,
  HeaderGlobalAction,
  Content,
  Theme
} from '@carbon/react'
import { Notification } from '@carbon/icons-react'
import { AUTH_METHOD } from '../config/auth'
import { UserMenu } from '../components/UserMenu'
import { AutheliaUserMenu } from '../components/AutheliaUserMenu'

const UserMenuComponent = AUTH_METHOD === 'authelia-http' ? AutheliaUserMenu : UserMenu;

export const Route = createRootRoute({
  component: () => (
    <Theme theme="g10">
      <Header aria-label="Digital Citizen Charter">
        <HeaderName href="/" prefix="">
          DCC Admin Portal
        </HeaderName>
        <HeaderGlobalBar>
          <HeaderGlobalAction aria-label="Notifications" tooltipAlignment="end">
            <Notification size={20} />
          </HeaderGlobalAction>
          <UserMenuComponent />
        </HeaderGlobalBar>
      </Header>
      <Content>
        <Outlet />
      </Content>
      <TanStackRouterDevtools />
    </Theme>
  ),
})