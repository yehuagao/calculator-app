import Calculator from '@/components/Calculator'

export default function Home() {
  return (
    <main className="min-h-screen bg-gradient-to-br from-gray-900 via-black to-gray-800 flex items-center justify-center p-4">
      <div className="w-full max-w-sm">
        <h1 className="text-2xl font-light text-center mb-8 text-white opacity-80">
          Calculator
        </h1>
        <Calculator />
      </div>
    </main>
  )
}
