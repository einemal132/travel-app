# Travel App

[![Build Status](https://img.shields.io/travis/com/your-username/travel-app.svg?style=flat-square)](https://travis-ci.com/your-username/travel-app)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg?style=flat-square)](https://opensource.org/licenses/MIT)

A comprehensive application for planning and managing your travels. Discover new destinations, create detailed itineraries, book flights and hotels, and share your experiences with a community of fellow travelers.

## ✨ Features

*   **Destination Discovery:** Explore destinations with rich content, photos, and reviews.
*   **Itinerary Planning:** Create day-by-day itineraries with activities, notes, and map views.
*   **Booking Integration:** (Planned) Seamlessly search for and book flights and hotels.
*   **Travel Journal:** Document your trips with notes, photos, and ratings.
*   **Community & Social:** Share your itineraries and discover trips from other users.
*   **Responsive Design:** Fully usable on desktop, tablet, and mobile devices.

## 💻 Tech Stack

This project is built with a modern technology stack:

*   **Frontend:** React, TypeScript, Tailwind CSS, Mapbox GL JS
*   **Backend:** Node.js, Express.js, PostgreSQL, Prisma
*   **Authentication:** JWT (JSON Web Tokens)
*   **Deployment:** Docker, Vercel (Frontend), Google Cloud Run (Backend)

## 🚀 Getting Started

Follow these instructions to get a copy of the project up and running on your local machine for development and testing purposes.

### Prerequisites

You'll need the following software installed on your machine:

*   [Node.js](https://nodejs.org/en/) (v18.x or newer)
*   [npm](https://www.npmjs.com/) or [yarn](https://yarnpkg.com/)
*   [PostgreSQL](https://www.postgresql.org/download/)
*   [Docker](https://www.docker.com/products/docker-desktop/) (optional, for containerized setup)

### Installation

1.  **Clone the repository:**
    ```bash
    git clone https://github.com/your-username/travel-app.git
    cd travel-app
    ```

2.  **Set up environment variables:**

    The backend server requires a `.env` file for configuration.

    ```bash
    cd server
    cp .env.example .env
    ```

    Now, open `server/.env` and fill in the required values, especially your `DATABASE_URL` and a `JWT_SECRET`.

3.  **Install dependencies:**

    Install dependencies for both the client and server.

    ```bash
    # Install server dependencies
    cd server
    npm install

    # Install client dependencies
    cd ../client
    npm install
    ```

4.  **Set up the database:**

    Run the Prisma migrations to set up your database schema.

    ```bash
    cd server
    npx prisma migrate dev
    ```

### Running the Application

You can run the frontend and backend servers in separate terminal windows.

1.  **Start the backend server:**
    ```bash
    # From the /server directory
    npm run dev
    ```
    The backend will be available at `http://localhost:8000`.

2.  **Start the frontend client:**
    ```bash
    # From the /client directory
    npm start
    ```
    The frontend development server will open at `http://localhost:3000`.

## 🤝 Contributing

Contributions are what make the open-source community such an amazing place to learn, inspire, and create. Any contributions you make are **greatly appreciated**.

Please read our `CONTRIBUTING.md` file for details on our code of conduct and the process for submitting pull requests.

## 📄 License

This project is licensed under the MIT License. See the LICENSE file for more details.

---

Happy travels! ✈️
