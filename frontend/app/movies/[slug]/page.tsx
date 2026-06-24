"use client"

import Image from "next/image"
import { useState, use } from "react"
import { movieSchedules, movieList } from "../../_mock/movies"
import { ScreeningSchedule } from "@/app/_components/types"
import { Button } from "@/components/ui/button"

const MoviePage = ({ params }: { params: Promise<{ slug: string }> }) => {
  const { slug } = use(params)
  const movieID = decodeURIComponent(slug)

  const movie = movieList[movieID]
  const schedules = movieSchedules[movieID]

  const [selectedSchedule, setSelectedSchedule] =
    useState<ScreeningSchedule | null>(null)

  // Format based on US English style
  const formatterTime = new Intl.DateTimeFormat("en-US", {
    hour: "2-digit",
    minute: "2-digit",
  })
  const formatterDay = new Intl.DateTimeFormat("en-US", {
    day: "2-digit",
  })
  const formatterMonth = new Intl.DateTimeFormat("en-US", {
    month: "long",
  })

  console.log("MoviePage rendered with schedule:", selectedSchedule)

  return (
    <div className="">
      <div className="mb-10 flex flex-col gap-2">
        {movie.imageAsset && (
          <Image
            placeholder="blur"
            src={movie.imageAsset}
            width={100}
            height={100}
            quality={50}
            alt={movie.title}
          />
        )}
        <h2 className="text-3xl font-bold">{movie.title}</h2>
        <p className="text-start text-wrap">{movie.description}</p>
      </div>
      {/* Schedule List */}
      <div className="flex flex-col gap-5">
        <h1 className="text-4xl font-bold">Schedules</h1>
        <div className="flex items-center gap-10">
          {schedules &&
            schedules.length > 0 &&
            schedules.map((schedule) => (
              <div
                className="flex flex-col gap-5"
                key={schedule.startTime.getHours()}
              >
                <div className="flex flex-col items-center justify-center rounded-md bg-white py-2 text-2xl font-bold text-black">
                  <p> {formatterMonth.format(schedule.startTime)}</p>
                  <p> {formatterDay.format(schedule.startTime)}</p>
                </div>
                <Button
                  className="flex cursor-pointer rounded-md bg-white px-4 py-2 text-black transition-all duration-300 hover:bg-blue-400 hover:font-bold hover:text-white"
                  onClick={() => setSelectedSchedule(schedule)}
                >
                  {formatterTime.format(schedule.startTime)} -{" "}
                  {formatterTime.format(schedule.endTime)}
                </Button>
              </div>
            ))}
        </div>
      </div>
    </div>
  )
}

export default MoviePage
