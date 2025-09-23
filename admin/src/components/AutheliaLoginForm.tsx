import React, { useState } from 'react';
import {
  Button,
  TextInput,
  PasswordInput,
  Form,
  InlineNotification,
  Loading,
  Stack,
} from '@carbon/react';
import { Login } from '@carbon/icons-react';

interface AutheliaLoginFormProps {
  onLogin: (username: string, password: string) => Promise<void>;
  loading?: boolean;
  error?: string;
}

export function AutheliaLoginForm({ onLogin, loading = false, error }: AutheliaLoginFormProps) {
  const [username, setUsername] = useState('');
  const [password, setPassword] = useState('');
  const [formError, setFormError] = useState<string | null>(null);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setFormError(null);

    if (!username.trim() || !password.trim()) {
      setFormError('Please enter both username and password');
      return;
    }

    try {
      await onLogin(username.trim(), password);
    } catch (error) {
      setFormError(error instanceof Error ? error.message : 'Login failed');
    }
  };

  const displayError = error || formError;

  return (
    <div className="min-h-screen bg-gray-50 flex flex-col justify-center py-12 sm:px-6 lg:px-8">
      <div className="sm:mx-auto sm:w-full sm:max-w-md">
        <div className="text-center">
          <h2 className="text-3xl font-bold tracking-tight text-gray-900">
            DCC Admin Panel
          </h2>
          <p className="mt-2 text-sm text-gray-600">
            Sign in with your Authelia account
          </p>
        </div>
      </div>

      <div className="mt-8 sm:mx-auto sm:w-full sm:max-w-md">
        <div className="bg-white py-8 px-4 shadow sm:rounded-lg sm:px-10">
          <Form onSubmit={handleSubmit}>
            <Stack gap={6}>
              {displayError && (
                <InlineNotification
                  kind="error"
                  title="Authentication Error"
                  subtitle={displayError}
                  hideCloseButton
                />
              )}

              <TextInput
                id="username"
                labelText="Username"
                value={username}
                onChange={(e) => setUsername(e.target.value)}
                disabled={loading}
                autoComplete="username"
                required
              />

              <PasswordInput
                id="password"
                labelText="Password"
                value={password}
                onChange={(e: React.ChangeEvent<HTMLInputElement>) => setPassword(e.target.value)}
                disabled={loading}
                autoComplete="current-password"
                required
              />

              <Button
                type="submit"
                kind="primary"
                disabled={loading || !username.trim() || !password.trim()}
                renderIcon={loading ? Loading : Login}
                size="lg"
                className="w-full"
              >
                {loading ? 'Signing in...' : 'Sign in'}
              </Button>
            </Stack>
          </Form>

          <div className="mt-6">
            <div className="text-center text-xs text-gray-500">
              Powered by Authelia Authentication
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}