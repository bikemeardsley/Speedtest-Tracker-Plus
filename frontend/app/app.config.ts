export default defineAppConfig({
  // this fork's repo, where its releases and update checks come from; upstream is credited in the footer
  name: 'Speedtest Tracker+',
  repo: 'bikemeardsley/Speedtest-Tracker-Plus',
  upstreamRepo: 'henrywhitaker3/Speedtest-Tracker',
  ui: {
    colors: {
      // sky rather than upstream's green, so the fork is told apart at a glance
      primary: 'sky',
      neutral: 'zinc'
    }
  }
})
