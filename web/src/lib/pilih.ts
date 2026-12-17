import { base } from "./dom";
import { sumberDemo, sumberServer, type Sumber } from "./sumber";

export function pilihSumber(): Sumber {
  return import.meta.env.PUBLIC_MODE === "demo" ? sumberDemo(base()) : sumberServer(base());
}
