import { ChangeEvent, FormEvent, useEffect, useMemo, useRef, useState } from 'react'

type Message = {
  id: string
  room_id: string
  sender_id: string
  content: string
  type: 'text' | 'file' | 'emoji'
  file_url?: string
  created_at: string
  read_by?: string[]
}

type IncomingEvent =
  | { type: 'message'; payload: Message }
  | { type: 'receipt'; payload: { message_id: string; reader_id: string } }
  | { type: 'joined'; payload: { room_id: string } }

const API_BASE = import.meta.env.VITE_API_BASE ?? 'http://localhost:8080'
const WS_BASE = import.meta.env.VITE_WS_BASE ?? 'ws://localhost:8081'
const IMAGE_EXT = /\.(png|jpe?g|gif|webp|bmp|svg)$/i

const resolveFileUrl = (url?: string) => {
  if (!url) return ''
  if (url.startsWith('http://') || url.startsWith('https://')) {
    return url
  }
  if (url.startsWith('/')) {
    return `${API_BASE}${url}`
  }

  const normalized = url.replace(/\\/g, '/')
  const uploadsIdx = normalized.lastIndexOf('/uploads/')
  if (uploadsIdx >= 0) {
    const filename = normalized.substring(uploadsIdx + '/uploads/'.length)
    return `${API_BASE}/files/${filename}`
  }

  const filename = normalized.substring(normalized.lastIndexOf('/') + 1)
  return `${API_BASE}/files/by-name/${encodeURIComponent(filename)}`
}

const isImageUrl = (url?: string) => {
  if (!url) return false
  const clean = url.split('?')[0]
  return IMAGE_EXT.test(clean)
}

const sendReadReceipt = (ws: WebSocket | null, roomId: string, messageId: string) => {
  if (!ws) return
  ws.send(JSON.stringify({ type: 'read', room_id: roomId, message_id: messageId }))
}

export default function App() {
  const [userId, setUserId] = useState('')
  const [loginLoading, setLoginLoading] = useState(false)
  const [token, setToken] = useState('')
  const [roomId, setRoomId] = useState('class-1')
  const [messages, setMessages] = useState<Message[]>([])
  const [input, setInput] = useState('')
  const [wsState, setWsState] = useState<'idle' | 'connecting' | 'open' | 'closed'>('idle')
  const [statusMsg, setStatusMsg] = useState('')
  const [fileUploading, setFileUploading] = useState(false)

  const wsRef = useRef<WebSocket | null>(null)
  const tokenHeader = useMemo(() => (token ? { Authorization: `Bearer ${token}` } : {}), [token])

  const handleLogin = async (event: FormEvent) => {
    event.preventDefault()
    if (!userId) {
      setStatusMsg('请输入用户ID')
      return
    }
    setLoginLoading(true)
    setStatusMsg('')
    try {
      const res = await fetch(`${API_BASE}/login`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ user_id: userId })
      })
      if (!res.ok) throw new Error(await res.text())
      const data = (await res.json()) as { token: string }
      setToken(data.token)
      setStatusMsg('登录成功，可以加入班级')
    } catch (err) {
      setStatusMsg(err instanceof Error ? err.message : '登录失败')
    } finally {
      setLoginLoading(false)
    }
  }

  const connectWebSocket = () => {
    if (!token || !roomId) return
    setWsState('connecting')
    const ws = new WebSocket(`${WS_BASE}/ws?token=${token}`)
    wsRef.current = ws
    ws.onopen = () => {
      setWsState('open')
      ws.send(JSON.stringify({ type: 'join', room_id: roomId }))
      setStatusMsg(`已加入 ${roomId}`)
    }
    ws.onclose = () => {
      setWsState('closed')
      setStatusMsg('连接已断开')
    }
    ws.onerror = () => setStatusMsg('WebSocket 错误')
    ws.onmessage = (event) => {
      try {
        const data: IncomingEvent = JSON.parse(event.data)
        if (data.type === 'message') {
          setMessages((prev) => {
            const next = [...prev, data.payload]
            const shouldAck = data.payload.sender_id !== userId
            if (shouldAck) {
              sendReadReceipt(ws, data.payload.room_id, data.payload.id)
            }
            return next
          })
        } else if (data.type === 'receipt') {
          setMessages((prev) =>
            prev.map((msg) =>
              msg.id === data.payload.message_id
                ? {
                    ...msg,
                    read_by: Array.from(
                      new Set([...(msg.read_by ?? []), data.payload.reader_id])
                    ),
                  }
                : msg
            )
          )
        }
      } catch (err) {
        console.error('ws message error', err)
      }
    }
  }

  const loadHistory = async () => {
    if (!roomId) return
    try {
      const res = await fetch(`${API_BASE}/history/${roomId}?limit=100`, {
        headers: { ...tokenHeader }
      })
      if (!res.ok) throw new Error(await res.text())
      const data = (await res.json()) as { messages: Message[] }
      setMessages(data.messages ?? [])
      setTimeout(() => {
        data.messages?.forEach((msg) => {
          if (msg.sender_id !== userId) {
            sendReadReceipt(wsRef.current, msg.room_id, msg.id)
          }
        })
      }, 100)
    } catch (err) {
      setStatusMsg(err instanceof Error ? err.message : '加载历史失败')
    }
  }

  useEffect(() => {
    if (!token) return
    loadHistory()
    connectWebSocket()
    return () => {
      wsRef.current?.close()
      wsRef.current = null
      setWsState('idle')
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [token, roomId])

  const sendMessage = () => {
    if (!input.trim() || !wsRef.current) return
    wsRef.current.send(
      JSON.stringify({ type: 'message', room_id: roomId, content: input.trim(), msg_type: 'text' })
    )
    setInput('')
  }

  const handleFileChange = async (event: ChangeEvent<HTMLInputElement>) => {
    const file = event.target.files?.[0]
    if (!file || !token) return
    setFileUploading(true)
    try {
      const form = new FormData()
      form.append('file', file)
      const res = await fetch(`${API_BASE}/upload`, {
        method: 'POST',
        headers: { ...tokenHeader },
        body: form
      })
      if (!res.ok) throw new Error(await res.text())
      const data = (await res.json()) as { url: string }
      wsRef.current?.send(
        JSON.stringify({
          type: 'message',
          room_id: roomId,
          content: file.name,
          msg_type: 'file',
          file_url: data.url
        })
      )
      setStatusMsg('文件发送成功')
    } catch (err) {
      setStatusMsg(err instanceof Error ? err.message : '文件上传失败')
    } finally {
      setFileUploading(false)
      event.target.value = ''
    }
  }

  return (
    <div className="app">
      <header>
        <h1>校园聊天 Demo</h1>
        <p>后端：Gin + Gorilla WS + Redis + MySQL</p>
      </header>

      <section className="panel">
        {!token ? (
          <form onSubmit={handleLogin} className="login-form">
            <label>
              用户ID
              <input value={userId} onChange={(e) => setUserId(e.target.value)} placeholder="例如 alice" />
            </label>
            <button type="submit" disabled={loginLoading}>
              {loginLoading ? '登录中...' : '登录并获取 Token'}
            </button>
          </form>
        ) : (
          <div className="session-info">
            <div>
              <span>当前用户：</span>
              <strong>{userId}</strong>
            </div>
            <label>
              班级/房间
              <input value={roomId} onChange={(e) => setRoomId(e.target.value)} />
            </label>
            <button type="button" onClick={() => loadHistory()}>
              刷新历史
            </button>
          </div>
        )}
      </section>

      {token && (
        <>
          <section className="panel">
            <div className="status">
              <span>连接状态：{wsState}</span>
              {statusMsg && <span className="hint">{statusMsg}</span>}
            </div>
            <div className="chat-window">
              {messages.length === 0 && <p className="empty">暂无消息，发送第一条吧</p>}
              {messages.map((msg) => (
                <div
                  key={msg.id}
                  className={`message ${msg.sender_id === userId ? 'me' : 'others'}`}
                >
                  <div className="meta">
                    <strong>{msg.sender_id}</strong>
                    <span>{new Date(msg.created_at).toLocaleTimeString()}</span>
                  </div>
                  {msg.type === 'file' ? (
                    <div className="file-block">
                      {isImageUrl(msg.file_url || msg.content) && (
                        <img
                          src={resolveFileUrl(msg.file_url || msg.content)}
                          alt={msg.content || '文件预览'}
                          className="file-preview"
                        />
                      )}
                      <a href={resolveFileUrl(msg.file_url || msg.content)} target="_blank" rel="noreferrer">
                        📎 {msg.content || '下载文件'}
                      </a>
                    </div>
                  ) : (
                    <p>{msg.content}</p>
                  )}
                  {msg.read_by && msg.read_by.length > 0 && (
                    <span className="read-indicator">已读：{msg.read_by.join(', ')}</span>
                  )}
                </div>
              ))}
            </div>
            <div className="composer">
              <input
                type="text"
                placeholder="输入消息..."
                value={input}
                onChange={(e) => setInput(e.target.value)}
                onKeyDown={(e) => e.key === 'Enter' && sendMessage()}
              />
              <button type="button" onClick={sendMessage} disabled={!wsRef.current || input.trim().length === 0}>
                发送
              </button>
              <label className="upload-btn">
                {fileUploading ? '上传中...' : '发送文件'}
                <input type="file" onChange={handleFileChange} disabled={fileUploading} />
              </label>
            </div>
          </section>
        </>
      )}
    </div>
  )
}

