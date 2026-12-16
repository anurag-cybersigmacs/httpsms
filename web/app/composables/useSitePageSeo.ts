// Title, description and social cards for a public website page.
export function useSitePageSeo(options: {
  title: string
  description: string
  path: string
  socialTitle?: string
}) {
  const appStore = useAppStore()
  const base = (appStore.appData.url || '').replace(/\/+$/, '')
  const url = base ? `${base}${options.path}` : undefined
  const socialTitle = options.socialTitle ?? options.title

  useSeoMeta({
    title: options.title,
    description: options.description,
    ogTitle: socialTitle,
    ogDescription: options.description,
    ogType: 'website',
    ogUrl: url,
    ogImage: base ? `${base}/header.png` : undefined,
    twitterCard: 'summary_large_image',
    twitterTitle: socialTitle,
    twitterDescription: options.description,
  })
}
