import { StartGuide } from "@/components/discovery/start-guide";
import { discoveryMetadata } from "@/lib/seo/discovery";
import { entryTopic } from "@/lib/quiz";
import "./quiz.css";

export const generateMetadata = discoveryMetadata("start");
export default async function Start({ searchParams }: { searchParams: Promise<{ topic?: string }> }) {
  const topic = entryTopic((await searchParams).topic);
  return <StartGuide key={topic ?? "standard"} topic={topic} />;
}
