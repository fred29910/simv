import React from 'react'
import ReactDOM from 'react-dom/client'
import { PermissionGuard } from './components/PermissionGuard'
import { DataTable } from './islands/DataTable'
import { RichEditor } from './islands/RichEditor'

// Registry of all available React Islands components
const componentRegistry: Record<string, React.ComponentType<any>> = {
  PermissionGuard,
  DataTable,
  RichEditor,
}

// Read initial state set by Templ server
declare global {
  interface Window {
    __INITIAL_STATE__?: {
      user: {
        username: string
        roles: string[]
      }
      permissions: Record<string, boolean>
    }
  }
}

// Islands bootstrapper: find all React mount points
function bootstrapIslands() {
  const containers = document.querySelectorAll<HTMLElement>('[data-component]')
  
  containers.forEach((container) => {
    const componentName = container.dataset.component
    if (!componentName || !componentRegistry[componentName]) {
      console.warn(`[React Islands] Unknown component: ${componentName}`)
      return
    }
    
    // Parse data attributes as props
    const props: Record<string, any> = {}
    for (const key of container.dataset) {
      if (key === 'component') continue
      
      // Convert kebab-case to camelCase for prop names
      const propName = key.replace(/-([a-z])/g, (_, c) => c.toUpperCase())
      let value = container.dataset[key]
      
      // Try to parse JSON values
      try {
        value = JSON.parse(value!)
      } catch {
        // Keep as string
      }
      props[propName] = value
    }
    
    // Mount the React component
    const root = ReactDOM.createRoot(container)
    const Component = componentRegistry[componentName]
    root.render(
      <React.StrictMode>
        <Component {...props} />
      </React.StrictMode>
    )
  })
}

// Wait for DOM to be ready (also handles htmx content swaps)
document.addEventListener('DOMContentLoaded', bootstrapIslands)

// Re-bootstrap after htmx swaps content
document.addEventListener('htmx:afterSwap', (e) => {
  bootstrapIslands()
})
