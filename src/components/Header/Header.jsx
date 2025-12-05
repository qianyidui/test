import React from 'react';
import { Link } from 'react-router-dom';
import './Header.css';

function Header() {
  return (
    <header className="header">
      <div className="header__container">
        <div className="header__logo">
          <Link to="/" className="header__logo-link">
            <span className="header__logo-icon">🌾</span>
            <span className="header__logo-text">AgroBiz</span>
          </Link>
        </div>
        <nav className="header__nav">
          <Link to="/" className="header__nav-link">Products</Link>
        </nav>
      </div>
    </header>
  );
}

export default Header;
