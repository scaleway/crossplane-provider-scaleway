/*
Copyright 2022 Upbound Inc.
*/

package controller

import (
	ctrl "sigs.k8s.io/controller-runtime"

	"github.com/crossplane/upjet/v2/pkg/controller"

	project "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/account/project"
	sshkey "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/account/sshkey"
	binding "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/annotations/binding"
	key "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/annotations/key"
	value "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/annotations/value"
	runner "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/applesilicon/runner"
	server "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/applesilicon/server"
	group "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/autoscaling/group"
	policy "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/autoscaling/policy"
	scalinggroup "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/autoscaling/scalinggroup"
	template "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/autoscaling/template"
	serverbaremetal "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/baremetal/server"
	alert "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/billing/alert"
	budget "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/billing/budget"
	notification "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/billing/notification"
	snapshot "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/block/snapshot"
	volume "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/block/volume"
	alertmanager "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/cockpit/alertmanager"
	exporter "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/cockpit/exporter"
	source "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/cockpit/source"
	token "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/cockpit/token"
	container "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/container/container"
	containernamespace "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/container/containernamespace"
	cron "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/container/cron"
	domain "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/container/domain"
	tokencontainer "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/container/token"
	datalab "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/datalab/datalab"
	workflow "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/dataorchestrator/workflow"
	database "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/datawarehouse/database"
	deployment "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/datawarehouse/deployment"
	user "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/datawarehouse/user"
	record "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/domain/record"
	registration "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/domain/registration"
	zone "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/domain/zone"
	backendstage "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/edgeservices/backendstage"
	cachestage "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/edgeservices/cachestage"
	dnsstage "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/edgeservices/dnsstage"
	headstage "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/edgeservices/headstage"
	pipeline "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/edgeservices/pipeline"
	plan "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/edgeservices/plan"
	routestage "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/edgeservices/routestage"
	tlsstage "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/edgeservices/tlsstage"
	wafstage "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/edgeservices/wafstage"
	filesystem "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/file/filesystem"
	ip "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/flexibleip/ip"
	cronfunction "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/function/cron"
	domainfunction "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/function/domain"
	function "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/function/function"
	functionnamespace "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/function/functionnamespace"
	tokenfunction "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/function/token"
	apikey "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/iam/apikey"
	application "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/iam/application"
	certificate "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/iam/certificate"
	groupiam "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/iam/group"
	policyiam "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/iam/policy"
	saml "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/iam/saml"
	scim "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/iam/scim"
	sshkeyiam "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/iam/sshkey"
	tokeniam "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/iam/token"
	useriam "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/iam/user"
	deploymentinference "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/inference/deployment"
	model "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/inference/model"
	image "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/instance/image"
	ipinstance "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/instance/ip"
	placementgroup "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/instance/placementgroup"
	privatenic "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/instance/privatenic"
	securitygroup "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/instance/securitygroup"
	securitygrouprule "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/instance/securitygrouprule"
	serverinstance "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/instance/server"
	snapshotinstance "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/instance/snapshot"
	templateinstance "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/instance/template"
	userdata "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/instance/userdata"
	volumeinstance "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/instance/volume"
	link "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/interlink/link"
	policyinterlink "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/interlink/policy"
	device "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/iot/device"
	hub "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/iot/hub"
	network "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/iot/network"
	route "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/iot/route"
	ipipam "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/ipam/ip"
	ipreversedns "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/ipam/ipreversedns"
	definition "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/jobs/definition"
	trigger "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/jobs/trigger"
	acl "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/k8s/acl"
	cluster "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/k8s/cluster"
	pool "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/k8s/pool"
	clusterkafka "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/kafka/cluster"
	keykeymanager "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/keymanager/key"
	material "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/keymanager/material"
	backend "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/lb/backend"
	certificatelb "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/lb/certificate"
	frontend "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/lb/frontend"
	iplb "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/lb/ip"
	lb "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/lb/lb"
	privatenetwork "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/lb/privatenetwork"
	routelb "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/lb/route"
	alias "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/mailbox/alias"
	domainmailbox "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/mailbox/domain"
	forwarding "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/mailbox/forwarding"
	mailbox "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/mailbox/mailbox"
	deploymentmessageq "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/messageq/deployment"
	usermessageq "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/messageq/user"
	natsaccount "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/mnq/natsaccount"
	natscredentials "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/mnq/natscredentials"
	sns "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/mnq/sns"
	snscredentials "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/mnq/snscredentials"
	snstopic "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/mnq/snstopic"
	snstopicsubscription "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/mnq/snstopicsubscription"
	sqs "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/mnq/sqs"
	sqscredentials "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/mnq/sqscredentials"
	sqsqueue "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/mnq/sqsqueue"
	instance "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/mongodb/instance"
	snapshotmongodb "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/mongodb/snapshot"
	usermongodb "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/mongodb/user"
	aclobject "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/object/acl"
	bucket "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/object/bucket"
	configuration "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/object/configuration"
	lockconfiguration "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/object/lockconfiguration"
	object "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/object/object"
	policyobject "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/object/policy"
	websiteconfiguration "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/object/websiteconfiguration"
	deploymentopensearch "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/opensearch/deployment"
	useropensearch "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/opensearch/user"
	organization "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/partner/organization"
	providerconfig "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/providerconfig"
	aclrdb "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/rdb/acl"
	databaserdb "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/rdb/database"
	databasebackup "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/rdb/databasebackup"
	instancerdb "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/rdb/instance"
	privilege "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/rdb/privilege"
	readreplica "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/rdb/readreplica"
	snapshotrdb "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/rdb/snapshot"
	userrdb "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/rdb/user"
	clusterredis "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/redis/cluster"
	registrynamespace "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/registry/registrynamespace"
	connection "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/s2svpn/connection"
	customergateway "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/s2svpn/customergateway"
	gateway "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/s2svpn/gateway"
	policys2svpn "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/s2svpn/policy"
	sqldatabase "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/sdb/sqldatabase"
	secret "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/secrets/secret"
	version "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/secrets/version"
	domaintem "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/tem/domain"
	list "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/tem/list"
	webhook "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/tem/webhook"
	aclvpc "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/vpc/acl"
	connector "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/vpc/connector"
	gatewaynetwork "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/vpc/gatewaynetwork"
	privatenetworkvpc "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/vpc/privatenetwork"
	publicgateway "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/vpc/publicgateway"
	publicgatewaydhcp "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/vpc/publicgatewaydhcp"
	publicgatewayip "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/vpc/publicgatewayip"
	publicgatewaypatrule "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/vpc/publicgatewaypatrule"
	routevpc "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/vpc/route"
	rule "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/vpc/rule"
	vpc "github.com/scaleway/crossplane-provider-scaleway/internal/controller/namespaced/vpc/vpc"
)

// Setup creates all controllers with the supplied logger and adds them to
// the supplied manager.
func Setup(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		project.Setup,
		sshkey.Setup,
		binding.Setup,
		key.Setup,
		value.Setup,
		runner.Setup,
		server.Setup,
		group.Setup,
		policy.Setup,
		scalinggroup.Setup,
		template.Setup,
		serverbaremetal.Setup,
		alert.Setup,
		budget.Setup,
		notification.Setup,
		snapshot.Setup,
		volume.Setup,
		alertmanager.Setup,
		exporter.Setup,
		source.Setup,
		token.Setup,
		container.Setup,
		containernamespace.Setup,
		cron.Setup,
		domain.Setup,
		tokencontainer.Setup,
		datalab.Setup,
		workflow.Setup,
		database.Setup,
		deployment.Setup,
		user.Setup,
		record.Setup,
		registration.Setup,
		zone.Setup,
		backendstage.Setup,
		cachestage.Setup,
		dnsstage.Setup,
		headstage.Setup,
		pipeline.Setup,
		plan.Setup,
		routestage.Setup,
		tlsstage.Setup,
		wafstage.Setup,
		filesystem.Setup,
		ip.Setup,
		cronfunction.Setup,
		domainfunction.Setup,
		function.Setup,
		functionnamespace.Setup,
		tokenfunction.Setup,
		apikey.Setup,
		application.Setup,
		certificate.Setup,
		groupiam.Setup,
		policyiam.Setup,
		saml.Setup,
		scim.Setup,
		sshkeyiam.Setup,
		tokeniam.Setup,
		useriam.Setup,
		deploymentinference.Setup,
		model.Setup,
		image.Setup,
		ipinstance.Setup,
		placementgroup.Setup,
		privatenic.Setup,
		securitygroup.Setup,
		securitygrouprule.Setup,
		serverinstance.Setup,
		snapshotinstance.Setup,
		templateinstance.Setup,
		userdata.Setup,
		volumeinstance.Setup,
		link.Setup,
		policyinterlink.Setup,
		device.Setup,
		hub.Setup,
		network.Setup,
		route.Setup,
		ipipam.Setup,
		ipreversedns.Setup,
		definition.Setup,
		trigger.Setup,
		acl.Setup,
		cluster.Setup,
		pool.Setup,
		clusterkafka.Setup,
		keykeymanager.Setup,
		material.Setup,
		backend.Setup,
		certificatelb.Setup,
		frontend.Setup,
		iplb.Setup,
		lb.Setup,
		privatenetwork.Setup,
		routelb.Setup,
		alias.Setup,
		domainmailbox.Setup,
		forwarding.Setup,
		mailbox.Setup,
		deploymentmessageq.Setup,
		usermessageq.Setup,
		natsaccount.Setup,
		natscredentials.Setup,
		sns.Setup,
		snscredentials.Setup,
		snstopic.Setup,
		snstopicsubscription.Setup,
		sqs.Setup,
		sqscredentials.Setup,
		sqsqueue.Setup,
		instance.Setup,
		snapshotmongodb.Setup,
		usermongodb.Setup,
		aclobject.Setup,
		bucket.Setup,
		configuration.Setup,
		lockconfiguration.Setup,
		object.Setup,
		policyobject.Setup,
		websiteconfiguration.Setup,
		deploymentopensearch.Setup,
		useropensearch.Setup,
		organization.Setup,
		providerconfig.Setup,
		aclrdb.Setup,
		databaserdb.Setup,
		databasebackup.Setup,
		instancerdb.Setup,
		privilege.Setup,
		readreplica.Setup,
		snapshotrdb.Setup,
		userrdb.Setup,
		clusterredis.Setup,
		registrynamespace.Setup,
		connection.Setup,
		customergateway.Setup,
		gateway.Setup,
		policys2svpn.Setup,
		sqldatabase.Setup,
		secret.Setup,
		version.Setup,
		domaintem.Setup,
		list.Setup,
		webhook.Setup,
		aclvpc.Setup,
		connector.Setup,
		gatewaynetwork.Setup,
		privatenetworkvpc.Setup,
		publicgateway.Setup,
		publicgatewaydhcp.Setup,
		publicgatewayip.Setup,
		publicgatewaypatrule.Setup,
		routevpc.Setup,
		rule.Setup,
		vpc.Setup,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupGated creates all controllers with the supplied logger and adds them to
// the supplied manager gated.
func SetupGated(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		project.SetupGated,
		sshkey.SetupGated,
		binding.SetupGated,
		key.SetupGated,
		value.SetupGated,
		runner.SetupGated,
		server.SetupGated,
		group.SetupGated,
		policy.SetupGated,
		scalinggroup.SetupGated,
		template.SetupGated,
		serverbaremetal.SetupGated,
		alert.SetupGated,
		budget.SetupGated,
		notification.SetupGated,
		snapshot.SetupGated,
		volume.SetupGated,
		alertmanager.SetupGated,
		exporter.SetupGated,
		source.SetupGated,
		token.SetupGated,
		container.SetupGated,
		containernamespace.SetupGated,
		cron.SetupGated,
		domain.SetupGated,
		tokencontainer.SetupGated,
		datalab.SetupGated,
		workflow.SetupGated,
		database.SetupGated,
		deployment.SetupGated,
		user.SetupGated,
		record.SetupGated,
		registration.SetupGated,
		zone.SetupGated,
		backendstage.SetupGated,
		cachestage.SetupGated,
		dnsstage.SetupGated,
		headstage.SetupGated,
		pipeline.SetupGated,
		plan.SetupGated,
		routestage.SetupGated,
		tlsstage.SetupGated,
		wafstage.SetupGated,
		filesystem.SetupGated,
		ip.SetupGated,
		cronfunction.SetupGated,
		domainfunction.SetupGated,
		function.SetupGated,
		functionnamespace.SetupGated,
		tokenfunction.SetupGated,
		apikey.SetupGated,
		application.SetupGated,
		certificate.SetupGated,
		groupiam.SetupGated,
		policyiam.SetupGated,
		saml.SetupGated,
		scim.SetupGated,
		sshkeyiam.SetupGated,
		tokeniam.SetupGated,
		useriam.SetupGated,
		deploymentinference.SetupGated,
		model.SetupGated,
		image.SetupGated,
		ipinstance.SetupGated,
		placementgroup.SetupGated,
		privatenic.SetupGated,
		securitygroup.SetupGated,
		securitygrouprule.SetupGated,
		serverinstance.SetupGated,
		snapshotinstance.SetupGated,
		templateinstance.SetupGated,
		userdata.SetupGated,
		volumeinstance.SetupGated,
		link.SetupGated,
		policyinterlink.SetupGated,
		device.SetupGated,
		hub.SetupGated,
		network.SetupGated,
		route.SetupGated,
		ipipam.SetupGated,
		ipreversedns.SetupGated,
		definition.SetupGated,
		trigger.SetupGated,
		acl.SetupGated,
		cluster.SetupGated,
		pool.SetupGated,
		clusterkafka.SetupGated,
		keykeymanager.SetupGated,
		material.SetupGated,
		backend.SetupGated,
		certificatelb.SetupGated,
		frontend.SetupGated,
		iplb.SetupGated,
		lb.SetupGated,
		privatenetwork.SetupGated,
		routelb.SetupGated,
		alias.SetupGated,
		domainmailbox.SetupGated,
		forwarding.SetupGated,
		mailbox.SetupGated,
		deploymentmessageq.SetupGated,
		usermessageq.SetupGated,
		natsaccount.SetupGated,
		natscredentials.SetupGated,
		sns.SetupGated,
		snscredentials.SetupGated,
		snstopic.SetupGated,
		snstopicsubscription.SetupGated,
		sqs.SetupGated,
		sqscredentials.SetupGated,
		sqsqueue.SetupGated,
		instance.SetupGated,
		snapshotmongodb.SetupGated,
		usermongodb.SetupGated,
		aclobject.SetupGated,
		bucket.SetupGated,
		configuration.SetupGated,
		lockconfiguration.SetupGated,
		object.SetupGated,
		policyobject.SetupGated,
		websiteconfiguration.SetupGated,
		deploymentopensearch.SetupGated,
		useropensearch.SetupGated,
		organization.SetupGated,
		providerconfig.SetupGated,
		aclrdb.SetupGated,
		databaserdb.SetupGated,
		databasebackup.SetupGated,
		instancerdb.SetupGated,
		privilege.SetupGated,
		readreplica.SetupGated,
		snapshotrdb.SetupGated,
		userrdb.SetupGated,
		clusterredis.SetupGated,
		registrynamespace.SetupGated,
		connection.SetupGated,
		customergateway.SetupGated,
		gateway.SetupGated,
		policys2svpn.SetupGated,
		sqldatabase.SetupGated,
		secret.SetupGated,
		version.SetupGated,
		domaintem.SetupGated,
		list.SetupGated,
		webhook.SetupGated,
		aclvpc.SetupGated,
		connector.SetupGated,
		gatewaynetwork.SetupGated,
		privatenetworkvpc.SetupGated,
		publicgateway.SetupGated,
		publicgatewaydhcp.SetupGated,
		publicgatewayip.SetupGated,
		publicgatewaypatrule.SetupGated,
		routevpc.SetupGated,
		rule.SetupGated,
		vpc.SetupGated,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupWebhookWithManager registers conversion webhooks for all resource kinds in the group.
func SetupWebhookWithManager(mgr ctrl.Manager) error {
	for _, setup := range []func(ctrl.Manager) error{
		project.SetupWebhookWithManager,
		sshkey.SetupWebhookWithManager,
		binding.SetupWebhookWithManager,
		key.SetupWebhookWithManager,
		value.SetupWebhookWithManager,
		runner.SetupWebhookWithManager,
		server.SetupWebhookWithManager,
		group.SetupWebhookWithManager,
		policy.SetupWebhookWithManager,
		scalinggroup.SetupWebhookWithManager,
		template.SetupWebhookWithManager,
		serverbaremetal.SetupWebhookWithManager,
		alert.SetupWebhookWithManager,
		budget.SetupWebhookWithManager,
		notification.SetupWebhookWithManager,
		snapshot.SetupWebhookWithManager,
		volume.SetupWebhookWithManager,
		alertmanager.SetupWebhookWithManager,
		exporter.SetupWebhookWithManager,
		source.SetupWebhookWithManager,
		token.SetupWebhookWithManager,
		container.SetupWebhookWithManager,
		containernamespace.SetupWebhookWithManager,
		cron.SetupWebhookWithManager,
		domain.SetupWebhookWithManager,
		tokencontainer.SetupWebhookWithManager,
		datalab.SetupWebhookWithManager,
		workflow.SetupWebhookWithManager,
		database.SetupWebhookWithManager,
		deployment.SetupWebhookWithManager,
		user.SetupWebhookWithManager,
		record.SetupWebhookWithManager,
		registration.SetupWebhookWithManager,
		zone.SetupWebhookWithManager,
		backendstage.SetupWebhookWithManager,
		cachestage.SetupWebhookWithManager,
		dnsstage.SetupWebhookWithManager,
		headstage.SetupWebhookWithManager,
		pipeline.SetupWebhookWithManager,
		plan.SetupWebhookWithManager,
		routestage.SetupWebhookWithManager,
		tlsstage.SetupWebhookWithManager,
		wafstage.SetupWebhookWithManager,
		filesystem.SetupWebhookWithManager,
		ip.SetupWebhookWithManager,
		cronfunction.SetupWebhookWithManager,
		domainfunction.SetupWebhookWithManager,
		function.SetupWebhookWithManager,
		functionnamespace.SetupWebhookWithManager,
		tokenfunction.SetupWebhookWithManager,
		apikey.SetupWebhookWithManager,
		application.SetupWebhookWithManager,
		certificate.SetupWebhookWithManager,
		groupiam.SetupWebhookWithManager,
		policyiam.SetupWebhookWithManager,
		saml.SetupWebhookWithManager,
		scim.SetupWebhookWithManager,
		sshkeyiam.SetupWebhookWithManager,
		tokeniam.SetupWebhookWithManager,
		useriam.SetupWebhookWithManager,
		deploymentinference.SetupWebhookWithManager,
		model.SetupWebhookWithManager,
		image.SetupWebhookWithManager,
		ipinstance.SetupWebhookWithManager,
		placementgroup.SetupWebhookWithManager,
		privatenic.SetupWebhookWithManager,
		securitygroup.SetupWebhookWithManager,
		securitygrouprule.SetupWebhookWithManager,
		serverinstance.SetupWebhookWithManager,
		snapshotinstance.SetupWebhookWithManager,
		templateinstance.SetupWebhookWithManager,
		userdata.SetupWebhookWithManager,
		volumeinstance.SetupWebhookWithManager,
		link.SetupWebhookWithManager,
		policyinterlink.SetupWebhookWithManager,
		device.SetupWebhookWithManager,
		hub.SetupWebhookWithManager,
		network.SetupWebhookWithManager,
		route.SetupWebhookWithManager,
		ipipam.SetupWebhookWithManager,
		ipreversedns.SetupWebhookWithManager,
		definition.SetupWebhookWithManager,
		trigger.SetupWebhookWithManager,
		acl.SetupWebhookWithManager,
		cluster.SetupWebhookWithManager,
		pool.SetupWebhookWithManager,
		clusterkafka.SetupWebhookWithManager,
		keykeymanager.SetupWebhookWithManager,
		material.SetupWebhookWithManager,
		backend.SetupWebhookWithManager,
		certificatelb.SetupWebhookWithManager,
		frontend.SetupWebhookWithManager,
		iplb.SetupWebhookWithManager,
		lb.SetupWebhookWithManager,
		privatenetwork.SetupWebhookWithManager,
		routelb.SetupWebhookWithManager,
		alias.SetupWebhookWithManager,
		domainmailbox.SetupWebhookWithManager,
		forwarding.SetupWebhookWithManager,
		mailbox.SetupWebhookWithManager,
		deploymentmessageq.SetupWebhookWithManager,
		usermessageq.SetupWebhookWithManager,
		natsaccount.SetupWebhookWithManager,
		natscredentials.SetupWebhookWithManager,
		sns.SetupWebhookWithManager,
		snscredentials.SetupWebhookWithManager,
		snstopic.SetupWebhookWithManager,
		snstopicsubscription.SetupWebhookWithManager,
		sqs.SetupWebhookWithManager,
		sqscredentials.SetupWebhookWithManager,
		sqsqueue.SetupWebhookWithManager,
		instance.SetupWebhookWithManager,
		snapshotmongodb.SetupWebhookWithManager,
		usermongodb.SetupWebhookWithManager,
		aclobject.SetupWebhookWithManager,
		bucket.SetupWebhookWithManager,
		configuration.SetupWebhookWithManager,
		lockconfiguration.SetupWebhookWithManager,
		object.SetupWebhookWithManager,
		policyobject.SetupWebhookWithManager,
		websiteconfiguration.SetupWebhookWithManager,
		deploymentopensearch.SetupWebhookWithManager,
		useropensearch.SetupWebhookWithManager,
		organization.SetupWebhookWithManager,
		providerconfig.SetupWebhookWithManager,
		aclrdb.SetupWebhookWithManager,
		databaserdb.SetupWebhookWithManager,
		databasebackup.SetupWebhookWithManager,
		instancerdb.SetupWebhookWithManager,
		privilege.SetupWebhookWithManager,
		readreplica.SetupWebhookWithManager,
		snapshotrdb.SetupWebhookWithManager,
		userrdb.SetupWebhookWithManager,
		clusterredis.SetupWebhookWithManager,
		registrynamespace.SetupWebhookWithManager,
		connection.SetupWebhookWithManager,
		customergateway.SetupWebhookWithManager,
		gateway.SetupWebhookWithManager,
		policys2svpn.SetupWebhookWithManager,
		sqldatabase.SetupWebhookWithManager,
		secret.SetupWebhookWithManager,
		version.SetupWebhookWithManager,
		domaintem.SetupWebhookWithManager,
		list.SetupWebhookWithManager,
		webhook.SetupWebhookWithManager,
		aclvpc.SetupWebhookWithManager,
		connector.SetupWebhookWithManager,
		gatewaynetwork.SetupWebhookWithManager,
		privatenetworkvpc.SetupWebhookWithManager,
		publicgateway.SetupWebhookWithManager,
		publicgatewaydhcp.SetupWebhookWithManager,
		publicgatewayip.SetupWebhookWithManager,
		publicgatewaypatrule.SetupWebhookWithManager,
		routevpc.SetupWebhookWithManager,
		rule.SetupWebhookWithManager,
		vpc.SetupWebhookWithManager,
	} {
		if err := setup(mgr); err != nil {
			return err
		}
	}
	return nil
}
