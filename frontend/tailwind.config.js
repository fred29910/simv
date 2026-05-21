/** @type {import('tailwindcss').Config} */
module.exports = {
  content: [
    // Scan input.css so @apply directives' utilities are generated
    'frontend/src/styles/input.css',
    // Scan Go Templ templates for class names
    'backend/templates/**/*.templ',
    // Scan React Islands components
    'frontend/src/**/*.{ts,tsx}',
  ],
  safelist: [
    // Dynamic class names from Templ button_permission.templ (btnClass parameter)
    'btn-primary',
    'btn-danger',
    // Loading state (used with stat-card)
    'loading',
  ],
  theme: {
    extend: {},
  },
  plugins: [],
}
