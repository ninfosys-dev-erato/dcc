import { ReactNode } from 'react'
import {
  Header,
  HeaderContainer,
  HeaderGlobalAction,
  HeaderGlobalBar,
  HeaderMenuButton,
  HeaderName,
  SideNav,
  SideNavItems,
  SideNavLink,
  SkipToContent,
  Content,
  Theme,
} from '@carbon/react'
import {
  Notification,
  Home,
  UserMultiple,
  Settings,
} from '@carbon/icons-react'

interface AdminShellProps {
  userMenu: ReactNode
  children: ReactNode
}

type HeaderRenderProps = {
  isSideNavExpanded: boolean
  onClickSideNavExpand: () => void
}

export function AdminShell({ userMenu, children }: AdminShellProps) {
  return (
    <HeaderContainer
      render={({ isSideNavExpanded, onClickSideNavExpand }: HeaderRenderProps) => (
        <Theme theme="g10">
          <SkipToContent />
          <Header aria-label="DCC Admin Portal">
            <HeaderMenuButton
              aria-label="Open menu"
              isActive={isSideNavExpanded}
              onClick={onClickSideNavExpand}
            />
            <HeaderName href="/" prefix="DCC">
              Admin Portal
            </HeaderName>
            <HeaderGlobalBar>
              <HeaderGlobalAction aria-label="Notifications" tooltipAlignment="end">
                <Notification size={20} />
              </HeaderGlobalAction>
              {userMenu}
            </HeaderGlobalBar>
          </Header>
          <SideNav
            aria-label="Side navigation"
            expanded={isSideNavExpanded}
            isFixedNav
          >
            <SideNavItems>
              <SideNavLink href="/" renderIcon={Home}>
                Dashboard
              </SideNavLink>
              <SideNavLink
                href="#"
                renderIcon={UserMultiple}
                aria-disabled="true"
                tabIndex={-1}
                onClick={(event) => event.preventDefault()}
              >
                User Directory
              </SideNavLink>
              <SideNavLink
                href="#"
                renderIcon={Settings}
                aria-disabled="true"
                tabIndex={-1}
                onClick={(event) => event.preventDefault()}
              >
                System Settings
              </SideNavLink>
            </SideNavItems>
          </SideNav>
          <Content id="main-content" className="admin-shell__content">
            {children}
          </Content>
        </Theme>
      )}
    />
  )
}
