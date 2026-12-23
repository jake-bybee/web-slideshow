import type { Dispatch, SetStateAction } from "react";
import type { MediaAssetLocationMetadata } from "../components/metadata_icons";
import { appConfig } from "../config";

export async function fetchMetadataForPhoto(
  photoUrl: string,
  setMetadata: Dispatch<SetStateAction<MediaAssetLocationMetadata | null>>,
): Promise<void> {
  const assetId = photoUrl.match(/\/assets\/([0-9a-fA-F-]{36})/)?.[1];
  if (!assetId) {
    setMetadata(null);
    return;
  }

  const res = await fetch(`${appConfig.metadataUrl}/${assetId}`);
  if (!res.ok) {
    setMetadata(null);
    return;
  }

  setMetadata((await res.json()) as MediaAssetLocationMetadata);
}
