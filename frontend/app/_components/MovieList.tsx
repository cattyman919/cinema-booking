import { movieList } from "../_mock/movies"
import MovieCard from "./MovieCard"

const MovieList = () => {
  return (
    <div className="grid grid-cols-2 gap-10 md:grid-cols-4">
      {Object.values(movieList).map((movie) => (
        <MovieCard key={movie.title} movie={movie} />
      ))}
    </div>
  )
}

export default MovieList
