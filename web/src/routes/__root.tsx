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

export const Route = createRootRoute({
  component: () => (
    <Theme theme="g10">
      <Header aria-label="Digital Citizen Charter">
        <HeaderName href="/" prefix="">
          Digital Citizen Charter
        </HeaderName>
        <HeaderGlobalBar>
          <HeaderGlobalAction aria-label="Notifications" tooltipAlignment="end">
            <Notification size={20} />
          </HeaderGlobalAction>
        </HeaderGlobalBar>
      </Header>
      <Content>
        <Outlet />
      </Content>
      <TanStackRouterDevtools />
    </Theme>
  ),
})