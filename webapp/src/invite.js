// A team invite link is /signup_user_complete/?id=<InviteId>. The ID is only known on that page, so the login has to carry it for the server to join the team afterwards.
export const isSignupPage = (pathname) => pathname.startsWith('/signup_user_complete');

export const inviteIdOf = ({pathname, search}) => (isSignupPage(pathname) && new URLSearchParams(search).get('id')) || '';

export const connectQuery = ({returnTo, inviteId}) => `return_to=${encodeURIComponent(returnTo)}${inviteId ? `&invite_id=${encodeURIComponent(inviteId)}` : ''}`;
