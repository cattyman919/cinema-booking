import { StaticImageData } from "next/image"

export type Movie = {
  id: string
  title: string
  description: string
  imageAsset?: StaticImageData
  tags?: string[]
}

export type ScreeningSchedule = {
  startTime: Date
  endTime: Date
}
