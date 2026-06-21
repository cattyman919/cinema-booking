import { StaticImageData } from "next/image"

export type Movie = {
  title: string
  description: string
  imageAsset?: StaticImageData
  tags?: string[]
}
