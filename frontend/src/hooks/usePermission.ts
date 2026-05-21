import { useState, useEffect, useCallback } from 'react'

interface PermissionMap {
  [key: string]: boolean
}

interface UsePermissionReturn {
  permissions: PermissionMap
  hasPermission: (code: string) => boolean
  hasAnyPermission: (codes: string[]) => boolean
  hasAllPermissions: (codes: string[]) => boolean
  isLoading: boolean
  refresh: () => Promise<void>
}

// Cache permissions globally (shared across all React Islands)
let cachedPermissions: PermissionMap | null = null
let fetchPromise: Promise<PermissionMap> | null = null

async function fetchPermissions(): Promise<PermissionMap> {
  // Get CSRF token from cookie (set by Gin middleware)
  const getCookie = (name: string): string => {
    const value = `; ${document.cookie}`
    const parts = value.split(`; ${name}=`)
    if (parts.length === 2) return parts.pop()!.split(';').shift()!
    return ''
  }

  const response = await fetch('/api/auth/permissions', {
    method: 'GET',
    headers: {
      'Accept': 'application/json',
      'X-CSRF-Token': getCookie('csrf_token'),
    },
    credentials: 'include', // Send cookies
  })

  if (!response.ok) {
    throw new Error(`Failed to fetch permissions: ${response.status}`)
  }

  const data = await response.json()
  cachedPermissions = data.permissions || {}
  return cachedPermissions!
}

/**
 * usePermission - React hook for permission-based UI control
 * 
 * Usage:
 * ```tsx
 * const { hasPermission, hasAnyPermission, isLoading } = usePermission()
 * 
 * if (isLoading) return <Loading />
 * if (hasPermission('user:edit')) return <EditButton />
 * ```
 */
export function usePermission(): UsePermissionReturn {
  const [permissions, setPermissions] = useState<PermissionMap>(
    cachedPermissions || window.__INITIAL_STATE__?.permissions || {}
  )
  const [isLoading, setIsLoading] = useState(!cachedPermissions)

  const refresh = useCallback(async () => {
    setIsLoading(true)
    try {
      const perms = await fetchPermissions()
      setPermissions(perms)
    } catch (error) {
      console.error('[usePermission] Failed to load permissions:', error)
      // Fall back to initial state if available
      if (window.__INITIAL_STATE__?.permissions) {
        setPermissions(window.__INITIAL_STATE__.permissions)
      }
    } finally {
      setIsLoading(false)
    }
  }, [])

  useEffect(() => {
    if (!cachedPermissions) {
      refresh()
    }
  }, [refresh])

  const hasPermission = useCallback(
    (code: string): boolean => {
      return permissions[code] === true
    },
    [permissions]
  )

  const hasAnyPermission = useCallback(
    (codes: string[]): boolean => {
      return codes.some((code) => permissions[code] === true)
    },
    [permissions]
  )

  const hasAllPermissions = useCallback(
    (codes: string[]): boolean => {
      return codes.every((code) => permissions[code] === true)
    },
    [permissions]
  )

  return {
    permissions,
    hasPermission,
    hasAnyPermission,
    hasAllPermissions,
    isLoading,
    refresh,
  }
}
