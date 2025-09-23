import React, { useState } from 'react';
import {
  Button,
  OverflowMenu,
  OverflowMenuItem,
  Modal,
  ModalHeader,
  ModalBody,
  ModalFooter,
} from '@carbon/react';
import { UserAvatar, Logout } from '@carbon/icons-react';
import { useAuth } from '../hooks/useAuth';

export function UserMenu() {
  const { user, logout } = useAuth();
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