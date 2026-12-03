import { Link } from 'react-router'

export function SiteFooter() {
  return (
    <footer className="border-t-2 border-rule">
      <div className="page-grid py-6">
        <nav aria-label="Rodapé" className="col-span-12">
          <Link
            to="/privacidade"
            className="type-ui inline-flex min-h-11 items-center text-muted-foreground hover:text-foreground hover:underline"
          >
            Privacidade
          </Link>
        </nav>
      </div>
    </footer>
  )
}
