import Calculator from '@/components/Calculator'

export default function Home() {
  return (
    <main className="flex min-h-screen flex-col items-center justify-center">
      <div className="w-full max-w-md">
        <h1 className="text-3xl font-bold text-center mb-8 text-gray-800">
          Calculator App
        </h1>
        <Calculator />
      </div>
    </main>
  )
}
