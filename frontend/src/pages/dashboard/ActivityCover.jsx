import { useEffect, useState } from "react";
import { getActivityThumbnail } from "../../services/activityService";
import { getActivityFallbackImage } from "./activityArtwork";

export default function ActivityCover({ activity }) {
  const [imageUrl, setImageUrl] = useState("");
  const category = activity.activityCategory || activity.category;

  useEffect(() => {
    const controller = new AbortController();
    let objectUrl = "";
    setImageUrl("");

    getActivityThumbnail(activity.id, { signal: controller.signal })
      .then((image) => {
        if (!image || controller.signal.aborted) return;
        objectUrl = URL.createObjectURL(image);
        setImageUrl(objectUrl);
      })
      .catch((requestError) => {
        if (requestError.name === "AbortError" || requestError.code === "ERR_CANCELED") return;
      });

    return () => {
      controller.abort();
      if (objectUrl) URL.revokeObjectURL(objectUrl);
    };
  }, [activity.id]);

  const alt = imageUrl
    ? `Ảnh hoạt động: ${activity.title}`
    : `Ảnh minh họa ${category || "hoạt động sinh viên"}`;

  return (
    <div className="dashboard-event-card__image">
      <img
        src={imageUrl || getActivityFallbackImage(category)}
        alt={alt}
        loading="lazy"
      />
    </div>
  );
}
