import React from 'react';
import './Footer.css';

function Footer() {
  const currentYear = new Date().getFullYear();

  return (
    <footer className="footer">
      <div className="footer__container">
        <div className="footer__section">
          <h3>About Us</h3>
          <p>Quality agricultural products delivered to your door.</p>
        </div>
        <div className="footer__section">
          <h3>Quick Links</h3>
          <ul>
            <li><a href="#products">Products</a></li>
            <li><a href="#contact">Contact</a></li>
            <li><a href="#about">About</a></li>
          </ul>
        </div>
        <div className="footer__section">
          <h3>Contact</h3>
          <p>Email: info@agrobiz.com</p>
          <p>Phone: (555) 123-4567</p>
        </div>
      </div>
      <div className="footer__bottom">
        <p>&copy; {currentYear} AgroBiz. All rights reserved.</p>
      </div>
    </footer>
  );
}

export default Footer;
