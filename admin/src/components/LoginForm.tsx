import React, { useState } from 'react';
import {
  Button,
  TextInput,
  PasswordInput,
  Form,
  Stack,
  Layer,
  Heading,
  InlineNotification,
  Loading,
  Checkbox,
} from '@carbon/react';
import { Login } from '@carbon/icons-react';

interface LoginFormProps {
  onLogin: (username: string, password: string, remember?: boolean) => Promise<void>;
  loading?: boolean;
  error?: string;
}

export function LoginForm({ onLogin, loading = false, error }: LoginFormProps) {
  const [username, setUsername] = useState('');
  const [password, setPassword] = useState('');
  const [rememberMe, setRememberMe] = useState(false);
  const [fieldErrors, setFieldErrors] = useState<{
    username?: string;
    password?: string;
  }>({});

  const validateForm = () => {
    const errors: { username?: string; password?: string } = {};
    
    if (!username.trim()) {
      errors.username = 'Username is required';
    }
    
    if (!password) {
      errors.password = 'Password is required';
    }

    setFieldErrors(errors);
    return Object.keys(errors).length === 0;
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    
    if (!validateForm()) {
      return;
    }

    try {
      await onLogin(username, password, rememberMe);
    } catch (error) {
      // Error handling is done in parent component
    }
  };

  return (
    <div className="min-h-screen flex items-center justify-center bg-gray-50">
      <Layer className="w-full max-w-md">
        <div className="p-8">
          <div className="text-center mb-8">
            <Heading className="mb-2">Digital Citizen Charter</Heading>
            <p className="text-text-secondary">Admin Portal</p>
          </div>

          {error && (
            <InlineNotification
              kind="error"
              title="Authentication Failed"
              subtitle={error}
              hideCloseButton
              className="mb-6"
            />
          )}

          <Form onSubmit={handleSubmit} className="space-y-6">
            <Stack gap={6}>
              <TextInput
                id="username"
                labelText="Username"
                placeholder="Enter your username"
                value={username}
                onChange={(e) => setUsername(e.target.value)}
                invalid={!!fieldErrors.username}
                invalidText={fieldErrors.username}
                disabled={loading}
                autoComplete="username"
                autoFocus
              />

              <PasswordInput
                id="password"
                labelText="Password"
                placeholder="Enter your password"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                invalid={!!fieldErrors.password}
                invalidText={fieldErrors.password}
                disabled={loading}
                autoComplete="current-password"
              />

              <Button
                type="submit"
                disabled={loading || !username || !password}
                renderIcon={loading ? undefined : Login}
                className="w-full"
              >
                {loading ? (
                  <>
                    <Loading className="mr-2" small />
                    Signing in...
                  </>
                ) : (
                  'Sign in'
                )}
              </Button>

              <Checkbox
                id="remember-me"
                labelText="Keep me signed in on this device"
                checked={rememberMe}
                onChange={(_, { checked }) => setRememberMe(checked)}
                disabled={loading}
              />
            </Stack>
          </Form>

          <div className="mt-8 text-center text-sm text-text-secondary">
            <p>Need help? Contact your system administrator</p>
          </div>
        </div>
      </Layer>
    </div>
  );
}
