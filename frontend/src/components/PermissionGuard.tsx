import React from 'react'
import { usePermission } from '../hooks/usePermission'

interface PermissionGuardProps {
  /** Permission code required to view the children, e.g. "user:create" */
  code?: string
  /** Multiple permission codes - user needs ANY of these (works with code or codes) */
  codes?: string[]
  /** Mode: "any" (default) = user needs any of the codes, "all" = needs all codes */
  mode?: 'any' | 'all'
  /** Fallback content to render instead of children when unauthorized */
  fallback?: React.ReactNode
  /** Render as disabled instead of hidden */
  disabled?: boolean
  /** Children to render when authorized */
  children: React.ReactNode
}

/**
 * PermissionGuard - Conditionally renders content based on user permissions
 * 
 * Usage:
 * ```tsx
 * <PermissionGuard code="user:create">
 *   <button onClick={createUser}>新增用户</button>
 * </PermissionGuard>
 * 
 * <PermissionGuard code="user:delete" fallback={<button disabled>无权删除</button>}>
 *   <button onClick={deleteUser}>删除用户</button>
 * </PermissionGuard>
 * 
 * <PermissionGuard codes={['admin:panel', 'settings:view']} mode="any">
 *   <AdminLink />
 * </PermissionGuard>
 * ```
 */
export function PermissionGuard({
  code,
  codes,
  mode = 'any',
  fallback = null,
  disabled = false,
  children,
}: PermissionGuardProps): React.ReactElement | null {
  const { hasPermission, hasAnyPermission, hasAllPermissions } = usePermission()

  const hasAccess = React.useMemo(() => {
    if (code) {
      return hasPermission(code)
    }
    if (codes && codes.length > 0) {
      return mode === 'all'
        ? hasAllPermissions(codes)
        : hasAnyPermission(codes)
    }
    // No permission requirements = always visible
    return true
  }, [code, codes, mode, hasPermission, hasAnyPermission, hasAllPermissions])

  if (!hasAccess) {
    if (disabled) {
      // Render children but disabled
      return (
        <span style={{ opacity: 0.5, cursor: 'not-allowed' }} title="无权限">
          {children}
        </span>
      )
    }
    return <>{fallback}</>
  }

  return <>{children}</>
}
