import { Button, Heading, Section, Text } from "react-email"
import { copyStyle, headingStyle, PublicationLayout } from "./components/publication-layout"
import type { SubscriberConfirmationProps } from "./generated/props"

export default function SubscriberConfirmation({ ConfirmationURL, VerificationCode }: SubscriberConfirmationProps) {
  return <PublicationLayout title="Confirm Your Email Address" preview="Confirm your email address to finish subscribing.">
    <Heading as="h1" className="publication-title" style={headingStyle}>Confirm Your Email Address</Heading>
    <Text style={copyStyle}>Confirm your email address to receive new articles and newsletters.</Text>
    <Button href={ConfirmationURL} style={{ backgroundColor: "#625afa", borderRadius: 5, color: "#ffffff", display: "block", fontSize: 16, fontWeight: "bold", lineHeight: "24px", margin: "24px 0", padding: "8px 0", textAlign: "center" }}>Confirm My Email</Button>
    <Text style={copyStyle}>Open the confirmation page and enter this code:</Text>
    <Section style={{ backgroundColor: "#f6f9fc", borderRadius: 8, padding: 24, textAlign: "center", margin: "16px 0" }}>
      <Text style={{ color: "#687385", fontSize: 12, fontWeight: "bold", letterSpacing: 1, lineHeight: "16px", margin: "0 0 8px" }}>VERIFICATION CODE</Text>
      <Text style={{ color: "#625afa", fontFamily: "'Courier New', Courier, monospace", fontSize: 36, fontWeight: "bold", letterSpacing: 8, lineHeight: "44px", margin: 0 }}>{VerificationCode}</Text>
    </Section>
    <Text style={copyStyle}>Or copy and paste this link into your browser:</Text>
    <Text style={{ ...copyStyle, color: "#625afa", wordBreak: "break-all" }}>{ConfirmationURL}</Text>
    <Text style={copyStyle}>This code expires in 24 hours. If you did not subscribe, you can ignore this email.</Text>
  </PublicationLayout>
}
