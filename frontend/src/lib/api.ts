const getBaseUrl = (): string => {
  // Always use relative /api so requests go through Next.js reverse proxy rewrites
  // This guarantees 100% compatibility across Ngrok, LAN IP (192.168.x.x), Docker, and Localhost
  return "/api";
};

export interface ApiResponse<T = unknown> {
  success: boolean;
  message: string;
  data?: T;
  error?: unknown;
}

export const api = {
  getToken(): string | null {
    // JWT is stored in an HttpOnly cookie set by the backend; never expose it to JS storage.
    return null;
  },

  setToken(_token: string) {
    void _token;
    if (typeof window !== "undefined") {
      localStorage.removeItem("bps_auth_token");
    }
  },

  removeToken() {
    if (typeof window !== "undefined") {
      localStorage.removeItem("bps_auth_token");
    }
  },

  async request<T = unknown>(
    endpoint: string,
    options: RequestInit = {}
  ): Promise<ApiResponse<T>> {
    const headers: Record<string, string> = {
      ...(options.headers as Record<string, string>),
    };

    // Default to JSON if body is not FormData
    if (!(options.body instanceof FormData) && !headers["Content-Type"]) {
      headers["Content-Type"] = "application/json";
    }

    const cleanEndpoint = endpoint.startsWith("/") ? endpoint : `/${endpoint}`;
    const base = getBaseUrl();
    const url = `${base}${cleanEndpoint.startsWith("/api") ? cleanEndpoint.replace(/^\/api/, "") : cleanEndpoint}`;

    try {
      const response = await fetch(url, {
        ...options,
        headers,
        credentials: "include",
      });

      const text = await response.text();
      let data: Partial<ApiResponse<T>> = {};
      try {
        data = text ? (JSON.parse(text) as Partial<ApiResponse<T>>) : {};
      } catch {
        if (!response.ok) {
          throw new Error(text || `HTTP error! status: ${response.status}`);
        }
        data = { success: true, message: text };
      }

      if (!response.ok) {
        const errMsg =
          data.message ||
          (typeof data.error === "string" ? data.error : "") ||
          `Request failed with status ${response.status}`;
        throw new Error(errMsg);
      }

      return data as ApiResponse<T>;
    } catch (error: unknown) {
      console.error(`API Error [${endpoint}]:`, error);
      throw error;
    }
  },

  get<T = unknown>(endpoint: string, options: RequestInit = {}) {
    return this.request<T>(endpoint, { ...options, method: "GET" });
  },

  post<T = unknown>(endpoint: string, body?: unknown, options: RequestInit = {}) {
    const isFormData = body instanceof FormData;
    return this.request<T>(endpoint, {
      ...options,
      method: "POST",
      body: isFormData ? body : JSON.stringify(body),
    });
  },

  put<T = unknown>(endpoint: string, body?: unknown, options: RequestInit = {}) {
    const isFormData = body instanceof FormData;
    return this.request<T>(endpoint, {
      ...options,
      method: "PUT",
      body: isFormData ? body : JSON.stringify(body),
    });
  },

  delete<T = unknown>(endpoint: string, options: RequestInit = {}) {
    return this.request<T>(endpoint, { ...options, method: "DELETE" });
  },
};
