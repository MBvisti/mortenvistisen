import { Hr, Img, Link, Text } from "react-email"
import { copyStyle, headingStyle, PublicationLayout } from "./components/publication-layout"
import type { ArticlePublishedProps } from "./generated/props"

export default function ArticlePublished({ Title, Excerpt, ImageURL, UnsubscribeURL }: ArticlePublishedProps) {
  return <PublicationLayout title={Title} preview={Excerpt}>
    <Text className="publication-title" style={headingStyle}>{Title}</Text>
    <Text style={copyStyle}>A new article has just been published.</Text>
    <Img src={ImageURL} alt="" width="504" style={{ display: "block", height: "auto", maxWidth: "100%", width: "504px", margin: "16px 0" }} />
    <Text style={copyStyle}>{Excerpt}</Text>
    <Hr style={{ borderColor: "#e6ebf1", margin: "32px 0" }} />
    <Text style={{ ...copyStyle, color: "#687385", fontSize: 12 }}>You are receiving this update because you subscribed. <Link href={UnsubscribeURL} style={{ color: "#625afa" }}>Unsubscribe</Link></Text>
  </PublicationLayout>
}
