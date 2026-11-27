import { Analytics } from '@vercel/analytics/next'
import { AntdRegistry } from '@ant-design/nextjs-registry'
import type { Metadata, Viewport } from 'next'
import AuthProvider from './AuthProvider'
import './globals.css'

export const metadata: Metadata = {
  title: 'Tribal Learning',
  description: 'Cursos y aprendizaje para el equipo Tribal.',
}

export const viewport: Viewport = {
  colorScheme: 'light',
  themeColor: '#f6f7f4',
}

export default function RootLayout({ children }: Readonly<{ children: React.ReactNode }>) {
  return <html lang="es" className="bg-background"><body className="antialiased"><AntdRegistry><AuthProvider>{children}</AuthProvider></AntdRegistry>{process.env.NODE_ENV === 'production' && <Analytics />}</body></html>
}
