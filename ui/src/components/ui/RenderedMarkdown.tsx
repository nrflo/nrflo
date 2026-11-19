import { memo } from 'react'
import ReactMarkdown, { type Components } from 'react-markdown'
import remarkGfm from 'remark-gfm'
import rehypeHighlight from 'rehype-highlight'
import rehypeRaw from 'rehype-raw'
import rehypeSanitize from 'rehype-sanitize'

interface RenderedMarkdownProps {
  content: string
  /** Render embedded HTML (e.g. <details>) through a sanitizer; highlight runs after so its classes survive. */
  allowHtml?: boolean
}

const REMARK_PLUGINS = [remarkGfm]
const REHYPE_HTML = [rehypeRaw, rehypeSanitize, rehypeHighlight]
const REHYPE_PLAIN = [rehypeHighlight]
const COMPONENTS: Components = {
  a: ({ href, children }) => (
    <a
      href={href}
      target="_blank"
      rel="noopener noreferrer"
    >
      {children}
    </a>
  ),
}

function RenderedMarkdownInner({ content, allowHtml = false }: RenderedMarkdownProps) {
  return (
    <div className="markdown-body">
      <ReactMarkdown
        remarkPlugins={REMARK_PLUGINS}
        rehypePlugins={allowHtml ? REHYPE_HTML : REHYPE_PLAIN}
        components={COMPONENTS}
      >
        {content}
      </ReactMarkdown>
    </div>
  )
}

export const RenderedMarkdown = memo(RenderedMarkdownInner)
