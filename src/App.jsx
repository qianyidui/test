import { BrowserRouter, Link, NavLink, Route, Routes } from 'react-router-dom'
import FarmIntro from './pages/FarmIntro'
import Home from './pages/Home'
import './App.css'

function App() {
  const currentYear = new Date().getFullYear()

  return (
    <BrowserRouter>
      <div className="app-shell">
        <header className="site-header">
          <div className="wrap">
            <Link className="brand" to="/">
              Greenfield Collective
            </Link>
            <nav className="site-nav">
              <NavLink to="/" end>
                Home
              </NavLink>
              <NavLink to="/farm">
                Farm
              </NavLink>
            </nav>
          </div>
        </header>

        <main className="site-main">
          <Routes>
            <Route path="/" element={<Home />} />
            <Route path="/farm" element={<FarmIntro />} />
            <Route path="*" element={<Home />} />
          </Routes>
        </main>

        <footer className="site-footer">
          <div className="wrap">
            <p>© {currentYear} Greenfield Collective. All rights reserved.</p>
          </div>
        </footer>
      </div>
    </BrowserRouter>
  )
}

export default App
