import type { Movie } from "../_components/types"

import TheDarkKnightPoster from "@/public/the-dark-knight.jpg"
import Dune2Poster from "@/public/dune2.webp"
import TheGodFatherPoster from "@/public/thegodfather.webp"
import ShanksawRedemption from "@/public/shanksaw-redemption.webp"
import InceptionPoster from "@/public/inception.webp"

export const movieList: Movie[] = [
  {
    title: "Shawshank Redemption",
    description:
      "Two imprisoned men bond over a number of years, finding solace and eventual redemption through acts of common decency.",
    imageAsset: ShanksawRedemption,
    tags: ["Drama", "Crime"],
  },
  {
    title: "The Godfather",
    description:
      "The aging patriarch of an organized crime dynasty transfers control of his clandestine empire to his reluctant son.",
    imageAsset: TheGodFatherPoster,
    tags: ["Crime", "Drama"],
  },
  {
    title: "The Dark Knight",
    description:
      "When the menace known as the Joker wreaks havoc and chaos on the people of Gotham, Batman must accept one of the greatest psychological and physical tests of his ability to fight injustice.",
    imageAsset: TheDarkKnightPoster,
    tags: ["Action", "Crime", "Drama"],
  },
  {
    title: "Dune 2",
    description:
      "Paul Atreides unites with Chani and the Fremen while seeking revenge against the conspirators who destroyed his family.",
    imageAsset: Dune2Poster,
    tags: ["Action", "Adventure", "Drama"],
  },
  {
    title: "Inception",
    description:
      "A thief who steals corporate secrets through the use of dream-sharing technology is given the inverse task of planting an idea into the mind of a CEO.",
    imageAsset: InceptionPoster,
    tags: ["Action", "Adventure", "Sci-Fi"],
  },
]
