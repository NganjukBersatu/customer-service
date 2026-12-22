export async function shrinkImage(file: File, maxBytes: number): Promise<File> {
  if (file.size <= maxBytes) return file

  const img = await createImageBitmap(file)
  const canvas = document.createElement('canvas')
  const longest = Math.max(img.width, img.height)

  try {
    for (let side = Math.min(2560, longest); side >= 320; side = Math.round(side * 0.75)) {
      canvas.width = Math.round((img.width * side) / longest)
      canvas.height = Math.round((img.height * side) / longest)
      const ctx = canvas.getContext('2d')!
      // JPEG tidak mendukung transparansi, jadi latarnya diisi putih.
      ctx.fillStyle = 'white'
      ctx.fillRect(0, 0, canvas.width, canvas.height)
      ctx.drawImage(img, 0, 0, canvas.width, canvas.height)

      const blob = await new Promise<Blob | null>((ok) => canvas.toBlob(ok, 'image/jpeg', 0.85))
      if (blob && blob.size <= maxBytes) {
        const name = file.name.replace(/\.\w+$/, '') + '.jpg'
        return new File([blob], name, { type: 'image/jpeg' })
      }
    }
    throw new Error('Gambar tidak dapat dikecilkan.')
  } finally {
    img.close()
  }
}