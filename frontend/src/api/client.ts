/**
 * Authenticated API client for React Islands
 * 
 * - Automatically attaches CSRF token from cookie
 * - Sends credentials (HttpOnly cookies) with every request
 * - Handles token refresh errors
 */

interface ApiOptions extends RequestInit {
  params?: Record<string, string>
}

function getCsrfToken(): string {
  const match = document.cookie.match(/(?:^|;\s*)csrf_token=([^;]*)/)
  return match ? decodeURIComponent(match[1]) : ''
}

export class ApiError extends Error {
  constructor(
    public status: number,
    message: string,
    public data?: any
  ) {
    super(message)
    this.name = 'ApiError'
  }
}

export async function apiClient<T = any>(
  endpoint: string,
  options: ApiOptions = {}
): Promise<T> {
  const { params, ...fetchOptions } = options

  // Build URL with query params
  let url = endpoint
  if (params) {
    const searchParams = new URLSearchParams(params)
    url += `?${searchParams.toString()}`
  }

  // Default headers
  const headers: Record<string, string> = {
    'Accept': 'application/json',
    ...(options.headers as Record<string, string>),
  }

  // Attach CSRF token for state-changing requests
  if (options.method && !['GET', 'HEAD', 'OPTIONS'].includes(options.method.toUpperCase())) {
    headers['X-CSRF-Token'] = getCsrfToken()
  }

  const response = await fetch(url, {
    ...fetchOptions,
    headers,
    credentials: 'include', // Always send cookies
  })

  if (!response.ok) {
    // Handle 401 - redirect to login
    if (response.status === 401) {
      window.location.href = '/login'
      throw new ApiError(401, '未登录或会话已过期')
    }
    
    // Handle 403 - permission denied
    if (response.status === 403) {
      throw new ApiError(403, '权限不足')
    }

    const errorData = await response.json().catch(() => null)
    throw new ApiError(
      response.status,
      errorData?.message || `请求失败 (${response.status})`,
      errorData
    )
  }

  return response.json()
}
