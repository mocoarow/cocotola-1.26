import { z } from "zod";

import type { BackendClient } from "./client.server";

const spaceSchema = z.object({
  spaceId: z.string(),
  organizationId: z.string(),
  ownerId: z.string(),
  keyName: z.string(),
  name: z.string(),
  spaceType: z.enum(["public", "private"]),
  deleted: z.boolean(),
});

export type Space = z.infer<typeof spaceSchema>;

const listSpacesResponseSchema = z.object({
  spaces: z
    .array(spaceSchema)
    .nullish()
    .transform((spaces) => spaces ?? []),
});

const parseSpaceList = (raw: unknown): Space[] => listSpacesResponseSchema.parse(raw).spaces;

export async function listSpaces(client: BackendClient): Promise<Space[]> {
  return client.get("auth", "/api/v1/auth/space", {
    source: "space:listSpaces",
    errorMessage: "Failed to fetch spaces",
    parse: parseSpaceList,
  });
}

export async function findPrivateSpace(client: BackendClient): Promise<Space | undefined> {
  const spaces = await listSpaces(client);
  return spaces.find((s) => s.spaceType === "private" && !s.deleted);
}
