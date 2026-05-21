import React, { useState } from 'react'
import DOMPurify from 'dompurify'

interface RichEditorProps {
  initialContent?: string
  placeholder?: string
  onSave?: (content: string) => void
}

/**
 * Rich text editor example - demonstrates XSS-safe rendering with DOMPurify
 * 
 * In a real app, you'd use a library like Slate, TipTap, or Quill.
 * This component shows the sanitization pattern regardless of editor choice.
 */
export function RichEditor({ initialContent = '', placeholder = '请输入内容...' }: RichEditorProps) {
  const [content, setContent] = useState(initialContent)

  const handleSave = () => {
    // Sanitize HTML before sending to server
    const sanitized = DOMPurify.sanitize(content, {
      ALLOWED_TAGS: ['p', 'b', 'i', 'u', 'ul', 'ol', 'li', 'a', 'img', 'br', 'strong', 'em', 'h1', 'h2', 'h3', 'blockquote', 'pre', 'code', 'table', 'thead', 'tbody', 'tr', 'th', 'td', 'span', 'div'],
      ALLOWED_ATTR: ['href', 'src', 'alt', 'class', 'id', 'style', 'target', 'rel'],
      ALLOW_DATA_ATTR: false,
    })

    fetch('/api/v1/content/save', {
      method: 'POST',
      credentials: 'include',
      headers: {
        'Content-Type': 'application/json',
        'X-CSRF-Token': getCookie('csrf_token'),
      },
      body: JSON.stringify({ content: sanitized }),
    })
  }

  return (
    <div className="rich-editor">
      <div className="editor-toolbar">
        <button onClick={() => document.execCommand('bold')}><b>B</b></button>
        <button onClick={() => document.execCommand('italic')}><i>I</i></button>
        <button onClick={() => document.execCommand('insertUnorderedList')}>UL</button>
        <button onClick={handleSave} className="btn btn-primary">保存</button>
      </div>
      <div
        className="editor-content"
        contentEditable
        suppressContentEditableWarning
        onInput={(e) => setContent(e.currentTarget.innerHTML)}
        dangerouslySetInnerHTML={{
          // Initial content is sanitized before being set
          __html: DOMPurify.sanitize(content),
        }}
        placeholder={placeholder}
      />
    </div>
  )
}

function getCookie(name: string): string {
  const value = `; ${document.cookie}`
  const parts = value.split(`; ${name}=`)
  if (parts.length === 2) return parts.pop()!.split(';').shift()!
  return ''
}
