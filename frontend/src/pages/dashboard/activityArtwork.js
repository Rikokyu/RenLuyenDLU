export function getActivityFallbackImage(category) {
  const normalized = String(category || "").toLocaleLowerCase("vi");

  if (normalized.includes("tình nguyện")) {
    return "/images/activity-covers/volunteer.svg";
  }
  if (normalized.includes("học thuật")) {
    return "/images/activity-covers/academic.svg";
  }
  if (normalized.includes("văn") || normalized.includes("thể") || normalized.includes("mỹ")) {
    return "/images/activity-covers/culture.svg";
  }
  if (normalized.includes("kỹ năng")) {
    return "/images/activity-covers/skills.svg";
  }
  return "/images/activity-covers/general.svg";
}
