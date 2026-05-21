import React, { useState, useEffect, useCallback } from 'react'
import { PermissionGuard } from '../components/PermissionGuard'

interface DataTableProps {
  api: string
  pageSize?: number
}

interface Column {
  key: string
  title: string
  sortable?: boolean
}

export function DataTable({ api, pageSize = 20 }: DataTableProps) {
  const [data, setData] = useState<any[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [page, setPage] = useState(1)
  const [sortBy, setSortBy] = useState<string>('')

  const fetchData = useCallback(async () => {
    setLoading(true)
    setError(null)
    try {
      const params = new URLSearchParams({
        page: String(page),
        page_size: String(pageSize),
        ...(sortBy ? { sort: sortBy } : {}),
      })
      const response = await fetch(`${api}?${params}`, {
        credentials: 'include',
        headers: { 'Accept': 'application/json' },
      })
      if (!response.ok) throw new Error(`HTTP ${response.status}`)
      const result = await response.json()
      setData(result.data || [])
    } catch (err) {
      setError(err instanceof Error ? err.message : '加载失败')
    } finally {
      setLoading(false)
    }
  }, [api, page, pageSize, sortBy])

  useEffect(() => {
    fetchData()
  }, [fetchData])

  if (loading) return <div className="table-loading">加载中...</div>
  if (error) return <div className="table-error">错误: {error}</div>

  return (
    <div className="data-table-container">
      <PermissionGuard code="user:create">
        <button className="btn btn-primary" onClick={() => alert('创建用户')}>
          新增用户
        </button>
      </PermissionGuard>
      <table className="data-table">
        <thead>
          <tr>
            <th onClick={() => setSortBy('id')}>ID</th>
            <th onClick={() => setSortBy('username')}>用户名</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          {data.map((row) => (
            <tr key={row.id}>
              <td>{row.id}</td>
              <td>{row.username}</td>
              <td>
                <PermissionGuard code="user:edit" fallback={<span>-</span>}>
                  <button className="btn btn-sm">编辑</button>
                </PermissionGuard>
                <PermissionGuard code="user:delete" fallback={null}>
                  <button className="btn btn-sm btn-danger">删除</button>
                </PermissionGuard>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
      <div className="pagination">
        <button disabled={page <= 1} onClick={() => setPage((p) => p - 1)}>
          上一页
        </button>
        <span>第 {page} 页</span>
        <button disabled={data.length < pageSize} onClick={() => setPage((p) => p + 1)}>
          下一页
        </button>
      </div>
    </div>
  )
}
