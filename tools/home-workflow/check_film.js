// Evaluate in the foreground on either localized homepage after hydration.
(async () => {
  const film = document.querySelector('.iso-film');
  const video = film.querySelector('video');
  const chapters = [...film.querySelectorAll('[data-seek]')];
  const play = document.querySelector('.iso-agent-prompt [data-workflow-link="demo"]');
  const waitFor = async (condition, message) => {
    const limit = performance.now() + 8000;
    while (!condition() && performance.now() < limit) {
      if (video.error) throw Error(video.error.message);
      await new Promise(resolve => setTimeout(resolve, 50));
    }
    if (!condition()) throw Error(message);
  };
  if (!play || chapters.length !== 3 || !video.controls || video.autoplay) throw Error('Missing demo controls');
  play.click();
  await waitFor(() => !video.paused && video.currentTime > 0, 'Hero did not start the demo');
  for (const i of [1, 2, 0]) {
    const link = chapters[i];
    const start = Number(link.dataset.seek);
    link.click();
    await waitFor(() => !video.paused && !video.seeking && video.currentTime > start &&
      video.currentTime < start + 4 && link.getAttribute('aria-current') === 'time', 'Failed to seek to ' + start);
    if (film.querySelectorAll('[aria-current=time]').length !== 1) throw Error('Ambiguous chapter');
  }
  window.scrollTo({top: 0, behavior: 'instant'});
  if (video.getBoundingClientRect().top > innerHeight - video.clientHeight * .2) {
    await waitFor(() => video.paused, 'Video continued offscreen');
  } else {
    video.pause();
  }
  return {chapters: chapters.length, duration: video.duration};
})();
