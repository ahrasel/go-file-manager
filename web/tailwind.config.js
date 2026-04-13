/** @type {import('tailwindcss').Config} */
export default {
    content: ['./index.html', './src/**/*.{vue,js,ts,jsx,tsx}'],
    theme: {
        extend: {
            fontFamily: {
                display: ['Space Grotesk', 'sans-serif'],
                body: ['Manrope', 'sans-serif'],
                mono: ['IBM Plex Mono', 'monospace']
            },
            colors: {
                canvas: '#f5f5f4',
                ink: '#1c1917',
                accent: '#0f766e',
                mist: '#ecfeff'
            }
        }
    },
    plugins: []
}
