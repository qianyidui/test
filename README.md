# Agricultural Marketplace - Product Pages UI

A React-based agricultural marketplace featuring category-driven product galleries, product filtering, and detailed product pages.

## Features

- **Product Gallery**: Browse all agricultural products with a responsive grid layout
- **Category Filtering**: Filter products by category with an intuitive button-based interface
- **Product Details**: View comprehensive product information including images, descriptions, and specifications
- **Responsive Design**: Fully responsive layout optimized for desktop, tablet, and mobile devices
- **Agricultural Theme**: Themed UI with earth tones and agricultural aesthetics
- **Error Handling**: Comprehensive error states with retry functionality
- **Loading States**: Visual feedback during data fetching

## Tech Stack

- **React 18**: Modern React with hooks
- **React Router DOM**: Client-side routing for product detail pages
- **Axios**: HTTP client for API communication
- **CSS3**: Responsive styling with CSS Grid and Flexbox

## Project Structure

```
src/
├── components/
│   ├── Layout/          # Main layout wrapper with header and footer
│   ├── Header/          # Navigation header
│   ├── Footer/          # Footer component
│   ├── CategoryFilter/  # Category filtering buttons
│   ├── ProductCard/     # Individual product card
│   ├── Loading/         # Loading spinner component
│   └── Error/           # Error display component
├── pages/
│   ├── ProductsPage.jsx       # Main products gallery page
│   ├── ProductDetailPage.jsx  # Individual product detail page
│   └── NotFoundPage.jsx       # 404 page
├── services/
│   └── api.js           # API client and service functions
├── App.jsx              # Main app component with routing
└── index.jsx            # React entry point
```

## Getting Started

### Prerequisites

- Node.js (v14 or higher)
- npm or yarn

### Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd agricultural-marketplace
```

2. Install dependencies:
```bash
npm install
```

3. Create a `.env` file based on `.env.example`:
```bash
cp .env.example .env
```

4. Update `.env` with your API endpoint:
```
REACT_APP_API_URL=http://localhost:3001/api
```

### Running the Development Server

```bash
npm start
```

The app will open in your browser at `http://localhost:3000`

### Building for Production

```bash
npm run build
```

## API Requirements

The application expects the following API endpoints:

### Get All Categories
```
GET /api/categories
Response: Array of { id, name }
```

### Get All Products (or filtered by category)
```
GET /api/products
GET /api/products?categoryId=<id>
Response: Array of { id, name, price, image, summary, description, category }
```

### Get Product by ID
```
GET /api/products/<id>
Response: { id, name, price, image, summary, description, category, details, inStock, originalPrice }
```

## Styling

The application uses a cohesive agricultural theme with the following color palette:

- **Primary Green**: `#2d5016` - Main brand color
- **Light Green**: `#8bc34a` - Accent color
- **Soil Brown**: `#8b7355` - Secondary color
- **Cream**: `#f9f9f7` - Background
- **Accent Gold**: `#d4a574` - Highlights

## Responsive Breakpoints

- Desktop: 1024px and above
- Tablet: 768px - 1023px
- Mobile: Below 768px

## Components

### ProductsPage
Main page displaying all products with category filtering.

Props: None (Manages its own state)

### ProductDetailPage
Shows detailed information about a single product, accessed via `/products/:id` route.

Props: Uses URL params via React Router

### CategoryFilter
Reusable component for filtering products by category.

Props:
- `categories`: Array of category objects
- `selectedCategory`: Currently selected category ID
- `onCategoryChange`: Callback for category selection
- `loading`: Boolean to disable buttons during loading

### ProductCard
Displays a product preview card with image, name, price, and summary.

Props:
- `product`: Product object

## Error Handling

The application handles errors gracefully with:
- Error boundary components
- Retry buttons for failed requests
- User-friendly error messages
- Loading states during async operations

## Future Enhancements

- Shopping cart functionality
- User authentication
- Product reviews and ratings
- Search functionality
- Wishlist feature
- Advanced filtering options
- Product recommendations

## License

MIT

## Support

For support, email info@agrobiz.com or visit https://agrobiz.com
