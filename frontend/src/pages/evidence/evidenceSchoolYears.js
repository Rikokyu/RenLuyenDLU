export const getRecentSchoolYears = () => {
  const [year, month] = new Intl.DateTimeFormat('sv-SE', {
    timeZone: 'Asia/Ho_Chi_Minh', year: 'numeric', month: '2-digit',
  }).format(new Date()).split('-').map(Number);
  const startYear = month >= 8 ? year : year - 1;
  return [startYear, startYear - 1, startYear - 2].map((start) => `${start}-${start + 1}`);
};
