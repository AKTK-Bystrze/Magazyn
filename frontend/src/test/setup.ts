import "@testing-library/jest-dom/vitest";
import { vi, beforeEach } from "vitest";

process.env.TZ = "UTC";

vi.stubGlobal("import", {
  meta: {
    env: {
      PUBLIC_BACKEND_URL: "http://localhost:8080",
      PUBLIC_SUPABASE_URL: "https://test.supabase.co",
      PUBLIC_SUPABASE_ANON_KEY: "test-anon-key",
    },
  },
});

beforeEach(() => {
  vi.clearAllMocks();
});
