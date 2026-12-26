import './site.css'
export const metadata = { title: 'Network field guide · C17' }
export default function Layout({ children }) {
  return (
    <html lang="en">
      <body>{children}</body>
    </html>
  )
}
