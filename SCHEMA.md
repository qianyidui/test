# Database Schema Documentation

## Overview

The Farm App database is built on MySQL 8.0 and contains three primary tables that support the farm product marketplace:

- **categories** - Product categories (Vegetables, Fruits, etc.)
- **products** - Individual farm products with pricing and availability
- **farm_info** - Farm profile and overview information

## Table Structure

### Categories Table

Stores product categories for organizational purposes.

**Columns:**

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | INT | PRIMARY KEY, AUTO_INCREMENT | Unique category identifier |
| name | VARCHAR(255) | NOT NULL, UNIQUE | Category name |
| description | TEXT | NULL | Full description of the category |
| slug | VARCHAR(255) | NOT NULL, UNIQUE | URL-friendly slug |
| icon_url | VARCHAR(500) | NULL | URL to category icon image |
| created_at | TIMESTAMP | DEFAULT CURRENT_TIMESTAMP | Creation timestamp |
| updated_at | TIMESTAMP | AUTO UPDATE | Last modification timestamp |

**Indexes:**
- `idx_categories_slug` on `slug` for fast lookups by URL slug

**Sample Data:**
- Vegetables
- Fruits
- Grains & Cereals
- Dairy & Eggs
- Honey & Jams

---

### Products Table

Stores individual farm products with pricing, images, and availability information.

**Columns:**

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | INT | PRIMARY KEY, AUTO_INCREMENT | Unique product identifier |
| category_id | INT | NOT NULL, FOREIGN KEY | Reference to categories table |
| name | VARCHAR(255) | NOT NULL | Product name |
| description | TEXT | NULL | Detailed product description |
| short_description | VARCHAR(500) | NULL | Brief product summary for listings |
| price | DECIMAL(10,2) | NOT NULL | Product price in USD |
| sku | VARCHAR(255) | UNIQUE, NULL | Stock keeping unit |
| stock_quantity | INT | DEFAULT 0 | Available quantity |
| image_url | VARCHAR(500) | NULL | Primary product image URL |
| additional_images | JSON | NULL | Array of additional image URLs |
| slug | VARCHAR(255) | NOT NULL, UNIQUE | URL-friendly slug |
| is_featured | BOOLEAN | DEFAULT FALSE | Flag for featured products |
| status | ENUM | DEFAULT 'active' | Product status (active, inactive, discontinued) |
| created_at | TIMESTAMP | DEFAULT CURRENT_TIMESTAMP | Creation timestamp |
| updated_at | TIMESTAMP | AUTO UPDATE | Last modification timestamp |

**Indexes:**
- `idx_products_category_id` on `category_id` for category-based filtering
- `idx_products_slug` on `slug` for URL lookups
- `idx_products_status` on `status` for status-based queries
- `idx_products_is_featured` on `is_featured` for featured product listings

**Foreign Keys:**
- `category_id` references `categories(id)` with ON DELETE RESTRICT

**Sample Products:**
- Organic Tomatoes (Vegetables)
- Baby Spinach (Vegetables)
- Strawberries (Fruits)
- Blueberries (Fruits)
- Free-Range Eggs (Dairy & Eggs)
- Organic Honey (Honey & Jams)
- And more...

---

### Farm Info Table

Stores comprehensive farm profile and overview information.

**Columns:**

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | INT | PRIMARY KEY, AUTO_INCREMENT | Unique farm record identifier |
| farm_name | VARCHAR(255) | NOT NULL | Name of the farm |
| description | TEXT | NULL | Brief farm description |
| overview_content | LONGTEXT | NULL | Rich HTML content for farm overview page |
| address | VARCHAR(500) | NULL | Street address |
| city | VARCHAR(255) | NULL | City name |
| state | VARCHAR(255) | NULL | State/province |
| postal_code | VARCHAR(20) | NULL | ZIP/postal code |
| country | VARCHAR(255) | NULL | Country name |
| phone | VARCHAR(20) | NULL | Contact phone number |
| email | VARCHAR(255) | NULL | Contact email address |
| website_url | VARCHAR(500) | NULL | Farm website URL |
| latitude | DECIMAL(10,8) | NULL | Geographic latitude for mapping |
| longitude | DECIMAL(11,8) | NULL | Geographic longitude for mapping |
| established_year | INT | NULL | Year farm was established |
| acres_farmed | DECIMAL(10,2) | NULL | Total farmed acreage |
| primary_image_url | VARCHAR(500) | NULL | Primary farm image/hero image |
| gallery_images | JSON | NULL | Array of additional farm images |
| social_media | JSON | NULL | JSON object with social media links |
| mission_statement | LONGTEXT | NULL | Farm's mission statement |
| farming_practices | TEXT | NULL | Description of farming practices and methods |
| certifications | JSON | NULL | Array of farm certifications (organic, non-GMO, etc.) |
| created_at | TIMESTAMP | DEFAULT CURRENT_TIMESTAMP | Creation timestamp |
| updated_at | TIMESTAMP | AUTO UPDATE | Last modification timestamp |

**Indexes:**
- `idx_farm_info_farm_name` on `farm_name` for farm lookup

**Sample Data:**
- Sunny Valley Organic Farm with comprehensive profile information

---

## Relationships

```
categories (1) ──────→ (N) products
```

- Each product belongs to exactly one category
- Categories can have multiple products
- Deleting a category is restricted if products exist

## Data Types

- **VARCHAR(N)** - Fixed-length strings for IDs, names, and URLs
- **TEXT** - Large text content (descriptions)
- **LONGTEXT** - Very large text content (HTML overviews, mission statements)
- **DECIMAL(10,2)** - Pricing and measurements with 2 decimal places
- **INT** - Whole numbers for IDs and quantities
- **BOOLEAN** - True/false flags
- **ENUM** - Fixed set of values (product status)
- **JSON** - Flexible data structures for images and metadata
- **TIMESTAMP** - Automatic date/time tracking
- **DECIMAL(10,8) / (11,8)** - GPS coordinates with high precision

## Character Set

All tables use `utf8mb4_unicode_ci` collation, which:
- Supports all Unicode characters including emojis
- Provides case-insensitive comparison
- Supports proper string sorting across languages

## Engine

All tables use the `InnoDB` storage engine, which provides:
- ACID transaction support
- Foreign key constraints
- Crash recovery
- Row-level locking
