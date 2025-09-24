import { useState } from 'react';
import {
  OverflowMenu,
  OverflowMenuItem,
  Modal,
  ModalBody,
  Tag,
} from '@carbon/react';
import { UserAvatar } from '@carbon/icons-react';
import { useAuthContext } from '../context/AuthContext';

export function UserMenu() {
  const { user, logout, isAdmin } = useAuthContext();
  const [showLogoutModal, setShowLogoutModal] = useState(false);

  if (!user) return null;

  const handleLogout = async () => {
    try {
      await logout();
    } catch (error) {
      console.error('Logout failed:', error);
    } finally {
      setShowLogoutModal(false);
    }
  };

  return (
    <>
      <div className="flex items-center gap-3">
        <div className="text-right">
          <p className="text-sm font-medium text-text-primary">{user.name || user.username}</p>
          <p className="text-xs text-text-secondary">{user.email}</p>
          <Tag type={isAdmin ? 'green' : 'cool-gray'} size="sm">
            {isAdmin ? 'Admin' : 'User'}
          </Tag>
        </div>
        
        <OverflowMenu
          renderIcon={UserAvatar}
          menuOptionsClass="min-w-48"
          flipped
        >
          <OverflowMenuItem
            itemText="Profile"
            disabled
          />
          <OverflowMenuItem
            itemText="Settings" 
            disabled
          />
          <OverflowMenuItem
            itemText="Sign out"
            onClick={() => setShowLogoutModal(true)}
            requireTitle
          />
        </OverflowMenu>
      </div>

      <Modal
        open={showLogoutModal}
        onRequestClose={() => setShowLogoutModal(false)}
        modalHeading="Sign out"
        primaryButtonText="Sign out"
        secondaryButtonText="Cancel"
        onRequestSubmit={handleLogout}
        danger
      >
        <ModalBody>
          <p>Are you sure you want to sign out? You will need to sign in again to access the admin panel.</p>
        </ModalBody>
      </Modal>
    </>
  );
}
