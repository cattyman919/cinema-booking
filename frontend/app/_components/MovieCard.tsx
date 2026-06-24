"use client"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Movie } from "./types"
import Image from "next/image"
import { Separator } from "@/components/ui/separator"
import { useRouter } from "next/navigation"

const MovieCard = ({ movie }: { movie: Movie }) => {
  const router = useRouter()
  const handleOnClick = () => {
    router.push(`/movies/${movie.id}`)
  }
  return (
    <Card
      onClick={handleOnClick}
      className="relative flex h-[400px] cursor-pointer flex-col gap-0 border py-0 pb-2 transition-colors duration-300 hover:border-blue-300"
    >
      <div className="relative h-[400px]">
        {movie.imageAsset && (
          <Image
            fill={true}
            placeholder="blur"
            objectFit="cover"
            className="w-full rounded-t-md object-cover"
            src={movie.imageAsset}
            quality={50}
            alt={movie.title}
          />
        )}
      </div>
      <Separator className="mt-0 p-0" />
      <CardHeader className="px-4 pt-2">
        <CardTitle className="font-bold">{movie.title}</CardTitle>
      </CardHeader>
      <CardContent className="flex h-full flex-col justify-between gap-4 py-2">
        <p>{movie.description}</p>
        {movie.tags && (
          <div className="flex flex-wrap gap-2">
            {movie.tags.map((tag) => (
              <span
                key={tag}
                className="rounded-full bg-primary px-2 py-1 text-xs text-primary-foreground"
              >
                {tag}
              </span>
            ))}
          </div>
        )}
      </CardContent>
    </Card>
  )
}

export default MovieCard
