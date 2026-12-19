package auth

import (
	"log/slog"

	b "github.com/lejeunel/vignette/adapters/web/builders"
	cfg "github.com/lejeunel/vignette/config"
	ntf "github.com/lejeunel/vignette/modules/notifier"
	sm "github.com/lejeunel/vignette/shared/session"
	reqpw "github.com/lejeunel/vignette/use-cases/user/forgot-password"
	respw "github.com/lejeunel/vignette/use-cases/user/reset-forgotten-password"
)

type Server struct {
	b.LoginPageBuilder
	b.ForgotPasswordBuilder
	b.ResetPasswordBuilder
	slog.Logger
	sm.SessionManager
	requestTokenItr  reqpw.Interactor
	ResetPasswordItr respw.Interactor
	baseURL          string
	ntf.Notifier
}

func New(
	baseURL string,
	cfg cfg.Config,
	basePageBuilder b.BasePageBuilder,
	logger slog.Logger,
	sm sm.SessionManager,
	nf ntf.Notifier,
	reqForgottenPw reqpw.Interactor,
	resForgottenPw respw.Interactor,
) Server {
	loginPageBuilder := b.NewLoginPageBuilder(basePageBuilder)
	MaybeSetupGoogle(&loginPageBuilder, baseURL, logger, cfg.GoogleClientId, cfg.GoogleClientSecret)
	MaybeSetupGithub(&loginPageBuilder, baseURL, logger, cfg.GithubClientId, cfg.GithubClientSecret)
	SetupOAuthSessionStore(cfg.SessionSecret, logger)
	return Server{
		loginPageBuilder,
		b.NewForgotPasswordBuilder(basePageBuilder),
		b.NewResetPasswordBuilder(basePageBuilder),
		logger,
		sm,
		reqForgottenPw,
		resForgottenPw,
		baseURL,
		nf,
	}
}
