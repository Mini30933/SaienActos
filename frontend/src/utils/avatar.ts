import { base_path } from "~/utils/config"

export const AVATAR_ACCEPT =
  "image/jpeg,image/png,image/webp,image/gif,image/bmp,image/avif,image/heic,image/heif,.jpg,.jpeg,.png,.webp,.gif,.bmp,.avif,.heic,.heif"
export const AVATAR_MAX_BYTES = 10 * 1024 * 1024
const AVATAR_EXTS = [
  "jpg",
  "jpeg",
  "png",
  "webp",
  "gif",
  "bmp",
  "avif",
  "heic",
  "heif",
]
const extOf = (name: string) => (name.split(".").pop() || "").toLowerCase()

/** 校验头像文件格式与大小，通过返回空字符串，否则返回错误提示 */
export const validateAvatarFile = (file: File): string => {
  const okType =
    /^image\/(jpeg|png|webp|gif|bmp|x-ms-bmp|avif|heic|heif)/.test(file.type) ||
    AVATAR_EXTS.includes(extOf(file.name))
  if (!okType) {
    return "头像仅支持 JPG / PNG / WebP / GIF / BMP / AVIF / HEIC 格式"
  }
  if (file.size > AVATAR_MAX_BYTES) {
    return "头像不能超过 10MB"
  }
  return ""
}

/**
 * 上传前压缩：浏览器能解码的图片（BMP、AVIF、Safari 下的 HEIC 等）统一缩放并转成
 * 不超过 512px 的 JPEG，手机拍的大图也能顺利上传。解码失败（如部分浏览器不认 HEIC）
 * 时原样返回，由服务端再尝试转换。
 */
export const prepareAvatarFile = async (file: File): Promise<File> => {
  if (file.type === "image/gif") return file
  const url = URL.createObjectURL(file)
  try {
    const img = await new Promise<HTMLImageElement>((resolve, reject) => {
      const el = new Image()
      el.onload = () => resolve(el)
      el.onerror = () => reject(new Error("decode failed"))
      el.src = url
    })
    const max = 512
    const nw = img.naturalWidth || 1
    const nh = img.naturalHeight || 1
    const scale = Math.min(1, max / Math.max(nw, nh))
    const w = Math.max(1, Math.round(nw * scale))
    const h = Math.max(1, Math.round(nh * scale))
    const canvas = document.createElement("canvas")
    canvas.width = w
    canvas.height = h
    const ctx = canvas.getContext("2d")
    if (!ctx) return file
    ctx.drawImage(img, 0, 0, w, h)
    const blob = await new Promise<Blob | null>((resolve) =>
      canvas.toBlob(resolve, "image/jpeg", 0.9),
    )
    if (!blob) return file
    return new File([blob], "avatar.jpg", { type: "image/jpeg" })
  } catch (e) {
    return file
  } finally {
    URL.revokeObjectURL(url)
  }
}

/** 头像访问地址（带版本号避免缓存） */
export const avatarUrl = (id: number, version?: string, bust = 0) => {
  const base = (base_path || "").replace(/\/$/, "")
  return `${base}/api/user/avatar/${id}?v=${encodeURIComponent(version || "")}-${bust}`
}