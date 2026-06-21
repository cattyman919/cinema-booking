import { Separator } from "@/components/ui/separator"
import MovieList from "./_components/MovieList"

export default function Page() {
  return (
    <div className="min-h-svh p-6">
      {/* Header */}
      <header className="flex w-full flex-col gap-3">
        <h1 className="text-4xl font-bold">Cinema Booking</h1>
        <Separator />
      </header>
      <div className="mt-6">
        <MovieList />
      </div>
    </div>
  )
}
