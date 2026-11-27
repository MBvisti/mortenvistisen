import type { ReactNode } from "react"
import { Body, Container, Head, Html, Section, Text } from "react-email"

const font = "-apple-system, 'SF Pro Display', 'SF Pro Text', Helvetica, sans-serif"

export const copyStyle = { color: "#414552", fontFamily: font, fontSize: 16, lineHeight: "24px", margin: "8px 0" }
export const headingStyle = { color: "#414552", fontFamily: font, fontSize: 28, lineHeight: "36px", fontWeight: 700, margin: "8px 0 32px" }

export function PublicationLayout({ title, preview, children }: { title: string, preview: string, children: ReactNode }) {
  return <Html lang="en">
    <Head><title>{title}</title><meta name="viewport" content="width=device-width" /><meta name="robots" content="noindex" />
      <style>{`@media only screen and (max-width:600px) { .publication-card { border-radius:0 !important; } .publication-content { padding-left:16px !important; padding-right:16px !important; } .publication-title { font-size:20px !important; line-height:28px !important; } }`}</style>
    </Head>
    <Body style={{ backgroundColor: "#f6f9fc", margin: 0, fontFamily: font }}>
      <div data-skip-in-text="true" style={{ display: "none", maxHeight: 0, overflow: "hidden", opacity: 0 }}>{preview}</div>
      <Container style={{ maxWidth: 600, width: "100%", paddingTop: 64 }}>
        <Section className="publication-card" style={{ backgroundColor: "#ffffff", borderRadius: 16 }}>
          <Section className="publication-content" style={{ padding: "40px 48px 72px" }}>{children}</Section>
        </Section>
        <Section className="publication-content" style={{ padding: "32px 48px 80px" }}>
          <Text style={{ color: "#687385", fontSize: 12, lineHeight: "20px", margin: 0 }}>
            This email relates to your account.<br />Powered by <strong>Andurel</strong>
          </Text>
        </Section>
      </Container>
    </Body>
  </Html>
}
