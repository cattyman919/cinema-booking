import type { Movie, ScreeningSchedule } from "../_components/types"

import TheDarkKnightPoster from "@/public/the-dark-knight.jpg"
import Dune2Poster from "@/public/dune2.webp"
import TheGodFatherPoster from "@/public/thegodfather.webp"
import ShanksawRedemption from "@/public/shanksaw-redemption.webp"
import InceptionPoster from "@/public/inception.webp"

export const movieList: Record<string, Movie> = {
  "shawshank-redemption": {
    id: "shawshank-redemption",
    title: "Shawshank Redemption",
    description:
      "Two imprisoned men bond over a number of years, finding solace and eventual redemption through acts of common decency.",
    imageAsset: ShanksawRedemption,
    tags: ["Drama", "Crime"],
  },
  "the-godfather": {
    id: "the-godfather",
    title: "The Godfather",
    description:
      "The aging patriarch of an organized crime dynasty transfers control of his clandestine empire to his reluctant son.",
    imageAsset: TheGodFatherPoster,
    tags: ["Crime", "Drama"],
  },
  "the-dark-knight": {
    id: "the-dark-knight",
    title: "The Dark Knight",
    description:
      "When the menace known as the Joker wreaks havoc and chaos on the people of Gotham, Batman must accept one of the greatest psychological and physical tests of his ability to fight injustice.",
    imageAsset: TheDarkKnightPoster,
    tags: ["Action", "Crime", "Drama"],
  },
  "dune-2": {
    id: "dune-2",
    title: "Dune 2",
    description:
      "Paul Atreides unites with Chani and the Fremen while seeking revenge against the conspirators who destroyed his family.",
    imageAsset: Dune2Poster,
    tags: ["Action", "Adventure", "Drama"],
  },
  inception: {
    id: "inception",
    title: "Inception",
    description:
      "A thief who steals corporate secrets through the use of dream-sharing technology is given the inverse task of planting an idea into the mind of a CEO.",
    imageAsset: InceptionPoster,
    tags: ["Action", "Adventure", "Sci-Fi"],
  },
}

export const movieSchedules: Record<
  keyof typeof movieList,
  ScreeningSchedule[]
> = {
  "shawshank-redemption": [
    {
      startTime: new Date("2024-07-01T14:00:00"),
      endTime: new Date("2024-07-01T16:30:00"),
    },
    {
      startTime: new Date("2024-07-01T19:00:00"),
      endTime: new Date("2024-07-01T21:30:00"),
    },
    {
      startTime: new Date("2024-07-02T11:00:00"),
      endTime: new Date("2024-07-02T13:30:00"),
    },
    {
      startTime: new Date("2024-07-02T16:00:00"),
      endTime: new Date("2024-07-02T18:30:00"),
    },
    {
      startTime: new Date("2024-07-03T20:00:00"),
      endTime: new Date("2024-07-03T22:30:00"),
    },
  ],
  "the-godfather": [
    {
      startTime: new Date("2024-07-01T15:00:00"),
      endTime: new Date("2024-07-01T18:00:00"),
    },
    {
      startTime: new Date("2024-07-01T20:00:00"),
      endTime: new Date("2024-07-01T23:00:00"),
    },
    {
      startTime: new Date("2024-07-02T14:00:00"),
      endTime: new Date("2024-07-02T17:00:00"),
    },
    {
      startTime: new Date("2024-07-03T18:30:00"),
      endTime: new Date("2024-07-03T21:30:00"),
    },
  ],
  "the-dark-knight": [
    {
      startTime: new Date("2024-07-01T17:00:00"),
      endTime: new Date("2024-07-01T19:30:00"),
    },
    {
      startTime: new Date("2024-07-01T20:30:00"),
      endTime: new Date("2024-07-01T23:00:00"),
    },
    {
      startTime: new Date("2024-07-02T12:00:00"),
      endTime: new Date("2024-07-02T14:30:00"),
    },
    {
      startTime: new Date("2024-07-02T18:00:00"),
      endTime: new Date("2024-07-02T20:30:00"),
    },
    {
      startTime: new Date("2024-07-03T21:00:00"),
      endTime: new Date("2024-07-03T23:30:00"),
    },
  ],
  "dune-2": [
    {
      startTime: new Date("2024-07-01T20:00:00"),
      endTime: new Date("2024-07-01T22:30:00"),
    },
    {
      startTime: new Date("2024-07-02T14:30:00"),
      endTime: new Date("2024-07-02T17:00:00"),
    },
    {
      startTime: new Date("2024-07-02T19:00:00"),
      endTime: new Date("2024-07-02T21:30:00"),
    },
    {
      startTime: new Date("2024-07-03T16:00:00"),
      endTime: new Date("2024-07-03T18:30:00"),
    },
  ],
  inception: [
    {
      startTime: new Date("2024-07-01T18:30:00"),
      endTime: new Date("2024-07-01T21:00:00"),
    },
    {
      startTime: new Date("2024-07-02T10:00:00"),
      endTime: new Date("2024-07-02T12:30:00"),
    },
    {
      startTime: new Date("2024-07-02T15:00:00"),
      endTime: new Date("2024-07-02T17:30:00"),
    },
    {
      startTime: new Date("2024-07-02T20:00:00"),
      endTime: new Date("2024-07-02T22:30:00"),
    },
    {
      startTime: new Date("2024-07-03T13:00:00"),
      endTime: new Date("2024-07-03T15:30:00"),
    },
    {
      startTime: new Date("2024-07-03T17:30:00"),
      endTime: new Date("2024-07-03T20:00:00"),
    },
  ],
}
