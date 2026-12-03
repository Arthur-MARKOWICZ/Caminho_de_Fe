/**
 * SiteHeader — cabeçalho de todas as telas (DESIGN.md › Navigation).
 *
 * Sem props. Marca "Caminhos / da Fé" em duas linhas à esquerda; no desktop
 * (≥768px) os destinos de `mainNav` à direita, o atual em tinta com
 * sublinhado de 3px na cor de sinal e `aria-current="page"`, e o "◑" no fim.
 * No fim, o estado da sessão (SessionControls). Abaixo de 768px mostra só a marca e o MobileMenu. Fio principal abaixo.
 */
import { Link, NavLink } from 'react-router'

import { SearchForm } from '@/components/SearchForm'
import { SessionControls } from '@/components/SessionControls'
import { MobileMenu } from '@/components/MobileMenu'
import { ThemeToggle } from '@/components/ThemeToggle'
import { mainNav } from '@/lib/navigation'

export function SiteHeader() {
  return (
    <header className="border-b-2 border-rule">
      <div className="page-grid items-end pt-5 pb-3 md:pt-6 md:pb-4">
        <Link
          to="/"
          className="col-span-8 self-center type-title font-extrabold tracking-[-0.025em] text-foreground md:col-span-3"
        >
          Caminhos
          <br />
          da Fé
        </Link>
        <nav
          aria-label="Principal"
          className="col-span-9 hidden justify-end md:flex"
        >
          <ul className="flex flex-wrap items-end justify-end gap-x-6 lg:gap-x-7">
            {mainNav.map((item) => (
              <li key={item.to}>
                <NavLink
                  to={item.to}
                  end={item.end}
                  className="type-ui inline-flex min-h-11 items-end border-b-[3px] border-transparent pb-1 text-muted-foreground hover:text-foreground aria-[current=page]:border-primary aria-[current=page]:text-foreground"
                >
                  {item.label}
                </NavLink>
              </li>
            ))}
            <li>
              <SearchForm className="w-44" />
            </li>
            <SessionControls layout="bar" />
            <li>
              <ThemeToggle className="pb-1" />
            </li>
          </ul>
        </nav>
        <div className="col-span-4 flex justify-end self-center md:hidden">
          <MobileMenu />
        </div>
      </div>
    </header>
  )
}
