/** @type {import('tailwindcss').Config} */
export default {
  content: ['./index.html', './src/**/*.{js,ts,jsx,tsx}'],
  theme: {
    extend: {
      fontFamily: {
        sans: [
          '-apple-system',
          'BlinkMacSystemFont',
          '"SF Pro Text"',
          '"SF Pro Display"',
          'Segoe UI',
          'Roboto',
          'Helvetica',
          'Arial',
          'sans-serif',
        ],
      },
      borderRadius: {
        'apple': '0.75rem',
        'apple-lg': '1.125rem',
        'apple-xl': '1.5rem',
        'apple-full': '9999px',
      },
      colors: {
        apple: {
          blue: '#007AFF',
          'blue-dark': '#0051D5',
          gray: '#8E8E93',
          'gray-2': '#AEAEB2',
          'gray-5': '#E5E5EA',
          'gray-6': '#F2F2F7',
          'gray-7': '#F9F9FB',
          red: '#FF3B30',
          green: '#34C759',
          orange: '#FF9500',
          indigo: '#5856D6',
        },
        sidebar: {
          DEFAULT: '#F6F6F6',
          hover: '#ECECEC',
          active: '#E1E1E1',
        },
      },
      boxShadow: {
        'apple': '0 1px 2px rgba(0, 0, 0, 0.04), 0 4px 12px rgba(0, 0, 0, 0.04)',
        'apple-lg': '0 4px 24px rgba(0, 0, 0, 0.08)',
      },
      backdropBlur: {
        'apple': '20px',
      },
    },
  },
  plugins: [],
}
