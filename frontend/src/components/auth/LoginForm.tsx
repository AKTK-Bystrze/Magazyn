import React, { useEffect, useState } from "react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { login } from "@/lib/api/auth";
import { USER_VALIDATION_MESSAGES } from "@/lib/config/constants";
import { defaultLogger as logger } from "@/lib/utils/logger";

interface LoginFormProps {
  onSuccess: (email: string) => void;
}

/**
 * Login form component handling email input and submission
 * Uses shared UI components and handles validation/error states
 */
export const LoginForm: React.FC<LoginFormProps> = ({ onSuccess }) => {
  const [email, setEmail] = useState("");
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const p = new URLSearchParams(window.location.hash.slice(1) || window.location.search);
    const errCode = p.get("error_code") || p.get("error");
    if (!errCode) return;

    if (errCode === "otp_expired" || errCode === "access_denied") {
      setError(USER_VALIDATION_MESSAGES.LOGIN_LINK_EXPIRED);
    } else if (errCode === "network") {
      setError(USER_VALIDATION_MESSAGES.LOGIN_NETWORK_ERROR);
    } else {
      setError(USER_VALIDATION_MESSAGES.LOGIN_FAILED);
    }
    window.history.replaceState({}, "", window.location.pathname);
  }, []);

  const validateEmail = (email: string) => {
    return /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email);
  };

  const handleSubmit = async (e: React.SyntheticEvent) => {
    e.preventDefault();
    setError(null);

    if (!email) {
      setError(USER_VALIDATION_MESSAGES.LOGIN_EMAIL_REQUIRED);
      return;
    }

    if (!validateEmail(email)) {
      setError(USER_VALIDATION_MESSAGES.LOGIN_EMAIL_INVALID);
      return;
    }

    setIsLoading(true);
    try {
      await login({ email });
      onSuccess(email);
    } catch (err: unknown) {
      logger.error("Login error:", { error: err });
      const rawMessage = err instanceof Error ? err.message : "";

      const status = (err as Error & { status?: number }).status;

      if (status === 422) {
        setError(USER_VALIDATION_MESSAGES.LOGIN_SIGNUP_DISABLED);
      } else if (rawMessage) {
        setError(rawMessage);
      } else {
        setError(USER_VALIDATION_MESSAGES.LOGIN_GENERIC_ERROR);
      }
    } finally {
      setIsLoading(false);
    }
  };

  return (
    <div className="grid gap-6">
      <form onSubmit={handleSubmit} className="space-y-4" data-testid="login-form">
        <div className="grid gap-2">
          <Label htmlFor="email">E-mail</Label>
          <Input
            id="email"
            data-testid="login-email-input"
            placeholder="name@example.com"
            type="email"
            autoCapitalize="none"
            autoComplete="email"
            autoCorrect="off"
            disabled={isLoading}
            value={email}
            onChange={(e) => {
              setEmail(e.target.value);
              if (error) {
                setError(null);
              }
            }}
          />
        </div>
        {error && (
          <Alert
            className="border-red-500/50 text-red-600 dark:border-red-500 dark:text-red-500 bg-red-50 dark:bg-red-900/10"
            data-testid="login-error-alert"
          >
            <AlertDescription>{error}</AlertDescription>
          </Alert>
        )}
        <Button
          type="button"
          onClick={handleSubmit}
          disabled={isLoading}
          className="w-full"
          data-testid="login-submit-button"
        >
          {isLoading && (
            <svg
              className="mr-2 h-4 w-4 animate-spin"
              xmlns="http://www.w3.org/2000/svg"
              fill="none"
              viewBox="0 0 24 24"
            >
              <circle
                className="opacity-25"
                cx="12"
                cy="12"
                r="10"
                stroke="currentColor"
                strokeWidth="4"
              ></circle>
              <path
                className="opacity-75"
                fill="currentColor"
                d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
              ></path>
            </svg>
          )}
          Zaloguj się przez E-mail
        </Button>
      </form>
    </div>
  );
};
