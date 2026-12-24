import MarkdownIt from 'markdown-it'

/** 文档元信息与正文 */
export interface DocItem {
    /** 文件名（去扩展名），作为路由参数 */
    name: string
    /** 标题，来自 frontmatter 的 title，缺省用文件名 */
    title: string
    /** 排序，来自 frontmatter 的 order，缺省 0 */
    order: number
    /** frontmatter 之后的 Markdown 正文 */
    source: string
}

/** 自动发现 src/docs 下的所有 md 文件（编译期完成，新增文件零代码改动） */
const modules = import.meta.glob('../docs/*.md', {
    query: '?raw',
    import: 'default',
    eager: true,
}) as Record<string, string>

/** 解析 frontmatter（--- 包裹的 key: value），不支持嵌套结构 */
function parseFrontmatter(source: string): { meta: Record<string, string>; body: string } {
    const match = source.match(/^---\r?\n([\s\S]*?)\r?\n---\r?\n?/)
    if (!match) return { meta: {}, body: source }

    const meta: Record<string, string> = {}
    for (const line of match[1].split(/\r?\n/)) {
        const idx = line.indexOf(':')
        if (idx > 0) meta[line.slice(0, idx).trim()] = line.slice(idx + 1).trim()
    }
    return { meta, body: source.slice(match[0].length) }
}

/** 全部文档，按 order 升序（同 order 按标题） */
export const docs: DocItem[] = Object.entries(modules)
    .map(([path, source]) => {
        const name = path.match(/([^/]+)\.md$/)?.[1] ?? path
        const { meta, body } = parseFrontmatter(source)
        return {
            name,
            title: meta.title || name,
            order: Number(meta.order) || 0,
            source: body,
        }
    })
    .sort((a, b) => a.order - b.order || a.title.localeCompare(b.title, 'zh-CN'))

/** 按路由参数名查找文档 */
export function getDoc(name: string): DocItem | undefined {
    return docs.find(doc => doc.name === name)
}

/* ---------- Markdown 渲染器 ---------- */

/** 生成标题锚点 id：小写、空白转连字符、剔除符号，保留中日文字符 */
function slugify(text: string): string {
    return text.trim().toLowerCase()
        .replace(/\s+/g, '-')
        .replace(/[^\p{L}\p{N}\-_]/gu, '')
}

const md = new MarkdownIt({ html: false, linkify: true })

// 给标题自动加 id，支持页内锚点跳转（markdown-guide 的 #代码块 等）
md.renderer.rules.heading_open = (tokens, idx, options, _env, self) => {
    const inline = tokens[idx + 1]
    if (inline?.type === 'inline') {
        tokens[idx].attrSet('id', slugify(inline.content))
    }
    return self.renderToken(tokens, idx, options)
}

/** 渲染 Markdown 为 HTML（已禁用原始 HTML，内容安全） */
export function renderMarkdown(source: string): string {
    return md.render(source)
}
