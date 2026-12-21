package sqlite

import (
	"crypto/sha256"
	"log/slog"

	itr "github.com/lejeunel/vignette/app/interactors"
	cfg "github.com/lejeunel/vignette/config"
	"github.com/lejeunel/vignette/modules/authorizer"

	tra "github.com/lejeunel/vignette/adapters/db/sqlite/transactors"
	aig "github.com/lejeunel/vignette/modules/archive-ingester"
	ev "github.com/lejeunel/vignette/modules/email-validator"
	el "github.com/lejeunel/vignette/modules/event-logger"
	iig "github.com/lejeunel/vignette/modules/image-ingester"
	jq "github.com/lejeunel/vignette/modules/job-queue"
	pv "github.com/lejeunel/vignette/modules/password-validator"
	rea "github.com/lejeunel/vignette/modules/reader"
	tk "github.com/lejeunel/vignette/modules/token"
)

func BuildInteractors(
	infra Infra,
	auth authorizer.Interface,
	logger slog.Logger,
	cfg cfg.Config,
	ts tk.TokenService,
) itr.Interactors {
	passwordTokenizer := tk.New(cfg.RandomPasswordLength)
	forgottenPasswordGen := tk.New(cfg.RandomPasswordLength)
	passwordValidator := pv.New(cfg.PasswordMinEntropy)
	emailValidator := ev.New()

	imstore := BuildImageStoreFromInfra(infra)
	eventlogger := el.New(infra.EventRepo, el.WithMaxNumTasksPerUser(cfg.MaxNumTasksPerUser))

	imageIngester := iig.New(
		infra.ImageRepo,
		infra.CollectionRepo,
		infra.LabelRepo,
		infra.AnnotationRepo,
		infra.MetaRepo,
		tra.NewStoreTransactor(infra.DB, infra.FilterParser, infra.OrderStrParser),
		infra.ImageFileStore,
		sha256.New,
		rea.NewImageSpecsDetector(cfg.AllowedImageMIMETypes),
	)
	archiveIngester := aig.New(imstore, imageIngester)
	jobQueue := jq.NewAsyncJobQueue(cfg.MaxConcurrentJobs)

	return itr.Interactors{
		Label: NewLabelInteractors(infra.LabelRepo, cfg.DefaultPageSize, cfg.MaxPageSize, auth),
		Collection: NewCollectionInteractors(
			infra.DB,
			infra.CollectionRepo,
			infra.ImageRepo,
			infra.AnnotationRepo,
			infra.GroupRepo,
			infra.ProfileRepo,
			imstore,
			eventlogger,
			logger,
			cfg.DefaultPageSize,
			auth,
			jobQueue,
		),
		Image: NewImageInteractors(
			infra.ImageRepo,
			infra.CollectionRepo,
			infra.AnnotationRepo,
			imstore,
			infra.ImageFileStore,
			infra.TempFileStore,
			imageIngester,
			archiveIngester,
			infra.FilterParser,
			infra.OrderParser,
			int64(cfg.MaxArchiveMB),
			eventlogger,
			logger,
			cfg.DefaultPageSize,
			cfg.MaxPageSize,
			auth,
			jobQueue,
		),
		User: NewUserInteractors(infra.UserRepo, infra.UserStore,
			infra.GroupRepo, infra.RoleRepo,
			ts,
			forgottenPasswordGen,
			passwordValidator,
			emailValidator,
			passwordTokenizer,
			passwordTokenizer,
			cfg.ForgotPasswordTokenExpirationMinutes,
			forgottenPasswordGen, auth),
		Annotation: NewAnnotationInteractors(
			imstore,
			infra.ImageRepo,
			infra.LabelRepo,
			infra.ProfileRepo,
			infra.AnnotationRepo,
			auth,
		),
		Group: NewGroupInteractors(infra.GroupRepo, auth),
		Role:  NewRoleInteractors(infra.RoleRepo, auth),
		Bootstrap: NewBootstrapInteractor(
			infra.UserRepo,
			infra.RoleRepo,
			passwordTokenizer,
			passwordValidator,
			emailValidator,
		),
		Metadata: NewMetadataInteractors(
			imstore,
			infra.MetaRepo,
			infra.CollectionRepo,
			infra.ImageRepo,
			auth,
		),
		Log: NewLogInteractors(eventlogger),
		Profile: NewProfileInteractors(infra.ProfileRepo, infra.GroupRepo,
			infra.LabelRepo, logger,
			cfg.DefaultPageSize, auth),
	}
}
