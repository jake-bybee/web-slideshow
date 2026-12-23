import type { Dispatch, SetStateAction } from "react";
import type { MediaAssetLocationMetadata } from "../components/metadata_icons";
import { appConfig } from "../config";

export async function fetchMetadataForPhoto(
  photoUrl: string,
  setMetadata: Dispatch<SetStateAction<MediaAssetLocationMetadata | null>>,
): Promise<void> {
  const match = photoUrl.match(/\/assets\/([0-9a-fA-F-]{36})/);
  const assetId = match ? match[1] : null;

  if (!assetId) {
    setMetadata(null);
    return;
  }
  const res = await fetch(`${appConfig.metadataUrl}/${assetId}`);

  if (!res.ok) {
    setMetadata(null);
    return;
  }

  const data: MediaAssetLocationMetadata = await res.json();
  setMetadata(data);
}
