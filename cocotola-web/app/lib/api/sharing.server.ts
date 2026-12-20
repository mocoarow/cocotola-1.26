import { z } from "zod";

import type { BackendClient } from "./client.server";

const publicWorkbookSchema = z.object({
  workbookId: z.string(),
  ownerId: z.string(),
  title: z.string(),
  description: z.string(),
  language: z.string(),
  createdAt: z.string(),
});

export type PublicWorkbook = z.infer<typeof publicWorkbookSchema>;

const sharedReferenceSchema = z.object({
  referenceId: z.string(),
  workbookId: z.string(),
  addedAt: z.string(),
});

export type SharedReference = z.infer<typeof sharedReferenceSchema>;

const sharedWorkbookSchema = sharedReferenceSchema.extend({
  title: z.string(),
  description: z.string(),
  language: z.string(),
});

export type SharedWorkbook = z.infer<typeof sharedWorkbookSchema>;

const listPublicResponseSchema = z.object({
  workbooks: z
    .array(publicWorkbookSchema)
    .nullish()
    .transform((workbooks) => workbooks ?? []),
});

const listSharedResponseSchema = z.object({
  references: z
    .array(sharedWorkbookSchema)
    .nullish()
    .transform((references) => references ?? []),
});

const parsePublicWorkbookList = (raw: unknown): PublicWorkbook[] =>
  listPublicResponseSchema.parse(raw).workbooks;

const parseSharedWorkbookList = (raw: unknown): SharedWorkbook[] =>
  listSharedResponseSchema.parse(raw).references;

const parseSharedReference = (raw: unknown): SharedReference => sharedReferenceSchema.parse(raw);

export async function listPublicWorkbooks(client: BackendClient): Promise<PublicWorkbook[]> {
  return client.get("question", "/api/v1/workbook/public", {
    source: "sharing:listPublicWorkbooks",
    errorMessage: "Failed to fetch public workbooks",
    parse: parsePublicWorkbookList,
  });
}

export async function listSharedWorkbooks(client: BackendClient): Promise<SharedWorkbook[]> {
  return client.get("question", "/api/v1/workbook/shared", {
    source: "sharing:listSharedWorkbooks",
    errorMessage: "Failed to fetch shared workbooks",
    parse: parseSharedWorkbookList,
  });
}

export async function shareWorkbook(
  client: BackendClient,
  workbookId: string,
): Promise<SharedReference> {
  const path = `/api/v1/workbook/${encodeURIComponent(workbookId)}/share`;
  return client.post("question", path, {
    source: "sharing:shareWorkbook",
    errorMessage: "Failed to share workbook",
    parse: parseSharedReference,
  });
}

export async function unshareWorkbook(client: BackendClient, referenceId: string): Promise<void> {
  const path = `/api/v1/workbook/shared/${encodeURIComponent(referenceId)}`;
  await client.delete("question", path, {
    source: "sharing:unshareWorkbook",
    errorMessage: "Failed to unshare workbook",
  });
}
