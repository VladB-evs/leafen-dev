import type { BlockContent, BlockType } from "@/lib/types";
import type { BroughtFile } from "./pastedFileCopies";

export interface PastedBlock {
  type: BlockType;
  content?: BlockContent;
  plainText?: string;
  children?: PastedBlock[];
  /** The file it named in the workspace it was copied in, which a paste in another brings (pastedFileCopies.ts). */
  brings?: BroughtFile;
}

export interface PastedEntry {
  depth: number;
  block: PastedBlock;
}
