// Ported from league/uri 7.10.1 (MIT).
package uri

import "strings"

// UriScheme identifies a registered scheme. PHP equivalent: League\Uri\UriScheme.
type UriScheme string

// SchemeType classifies a URI scheme. PHP equivalent: League\Uri\SchemeType.
type SchemeType uint8

const (
	// SchemeUnknown denotes unknown scheme structure. PHP equivalent: League\Uri\SchemeType::Unknown.
	SchemeUnknown SchemeType = iota
	// SchemeOpaque denotes opaque scheme structure. PHP equivalent: League\Uri\SchemeType::Opaque.
	SchemeOpaque
	// SchemeHierarchical denotes hierarchical scheme structure. PHP equivalent: League\Uri\SchemeType::Hierarchical.
	SchemeHierarchical
)
const (
	// SchemeAbout denotes about. PHP equivalent: League\Uri\UriScheme::About.
	SchemeAbout UriScheme = "about"
	// SchemeAcap denotes acap. PHP equivalent: League\Uri\UriScheme::Acap.
	SchemeAcap UriScheme = "acap"
	// SchemeBitcoin denotes bitcoin. PHP equivalent: League\Uri\UriScheme::Bitcoin.
	SchemeBitcoin UriScheme = "bitcoin"
	// SchemeGeo denotes geo. PHP equivalent: League\Uri\UriScheme::Geo.
	SchemeGeo UriScheme = "geo"
	// SchemeBlob denotes blob. PHP equivalent: League\Uri\UriScheme::Blob.
	SchemeBlob UriScheme = "blob"
	// SchemeAFP denotes afp. PHP equivalent: League\Uri\UriScheme::Afp.
	SchemeAFP UriScheme = "afp"
	// SchemeData denotes data. PHP equivalent: League\Uri\UriScheme::Data.
	SchemeData UriScheme = "data"
	// SchemeDict denotes dict. PHP equivalent: League\Uri\UriScheme::Dict.
	SchemeDict UriScheme = "dict"
	// SchemeDNS denotes dns. PHP equivalent: League\Uri\UriScheme::Dns.
	SchemeDNS UriScheme = "dns"
	// SchemeFile denotes file. PHP equivalent: League\Uri\UriScheme::File.
	SchemeFile UriScheme = "file"
	// SchemeFTP denotes ftp. PHP equivalent: League\Uri\UriScheme::Ftp.
	SchemeFTP UriScheme = "ftp"
	// SchemeGit denotes git. PHP equivalent: League\Uri\UriScheme::Git.
	SchemeGit UriScheme = "git"
	// SchemeGopher denotes gopher. PHP equivalent: League\Uri\UriScheme::Gopher.
	SchemeGopher UriScheme = "gopher"
	// SchemeHTTP denotes http. PHP equivalent: League\Uri\UriScheme::Http.
	SchemeHTTP UriScheme = "http"
	// SchemeHTTPS denotes https. PHP equivalent: League\Uri\UriScheme::Https.
	SchemeHTTPS UriScheme = "https"
	// SchemeIMAP denotes imap. PHP equivalent: League\Uri\UriScheme::Imap.
	SchemeIMAP UriScheme = "imap"
	// SchemeIMAPS denotes imaps. PHP equivalent: League\Uri\UriScheme::Imaps.
	SchemeIMAPS UriScheme = "imaps"
	// SchemeIPP denotes ipp. PHP equivalent: League\Uri\UriScheme::Ipp.
	SchemeIPP UriScheme = "ipp"
	// SchemeIPPS denotes ipps. PHP equivalent: League\Uri\UriScheme::Ipps.
	SchemeIPPS UriScheme = "ipps"
	// SchemeIRC denotes irc. PHP equivalent: League\Uri\UriScheme::Irc.
	SchemeIRC UriScheme = "irc"
	// SchemeIRCS denotes ircs. PHP equivalent: League\Uri\UriScheme::Ircs.
	SchemeIRCS UriScheme = "ircs"
	// SchemeJavascript denotes javascript. PHP equivalent: League\Uri\UriScheme::Javascript.
	SchemeJavascript UriScheme = "javascript"
	// SchemeLDAP denotes ldap. PHP equivalent: League\Uri\UriScheme::Ldap.
	SchemeLDAP UriScheme = "ldap"
	// SchemeLDAPS denotes ldaps. PHP equivalent: League\Uri\UriScheme::Ldaps.
	SchemeLDAPS UriScheme = "ldaps"
	// SchemeMagnet denotes magnet. PHP equivalent: League\Uri\UriScheme::Magnet.
	SchemeMagnet UriScheme = "magnet"
	// SchemeMailto denotes mailto. PHP equivalent: League\Uri\UriScheme::Mailto.
	SchemeMailto UriScheme = "mailto"
	// SchemeMMS denotes mms. PHP equivalent: League\Uri\UriScheme::Mms.
	SchemeMMS UriScheme = "mms"
	// SchemeMSRP denotes msrp. PHP equivalent: League\Uri\UriScheme::Msrp.
	SchemeMSRP UriScheme = "msrp"
	// SchemeMSRPS denotes msrps. PHP equivalent: League\Uri\UriScheme::Msrps.
	SchemeMSRPS UriScheme = "msrps"
	// SchemeMTQP denotes mtqp. PHP equivalent: League\Uri\UriScheme::Mtqp.
	SchemeMTQP UriScheme = "mtqp"
	// SchemeNews denotes news. PHP equivalent: League\Uri\UriScheme::News.
	SchemeNews UriScheme = "news"
	// SchemeNFS denotes nfs. PHP equivalent: League\Uri\UriScheme::Nfs.
	SchemeNFS UriScheme = "nfs"
	// SchemeNNTP denotes nntp. PHP equivalent: League\Uri\UriScheme::Nntp.
	SchemeNNTP UriScheme = "nntp"
	// SchemeNNTPS denotes nntps. PHP equivalent: League\Uri\UriScheme::Nntps.
	SchemeNNTPS UriScheme = "nntps"
	// SchemePKCS11 denotes pkcs11. PHP equivalent: League\Uri\UriScheme::Pkcs11.
	SchemePKCS11 UriScheme = "pkcs11"
	// SchemePOP denotes pop. PHP equivalent: League\Uri\UriScheme::Pop.
	SchemePOP UriScheme = "pop"
	// SchemeProspero denotes prospero. PHP equivalent: League\Uri\UriScheme::Prospero.
	SchemeProspero UriScheme = "prospero"
	// SchemeRedis denotes redis. PHP equivalent: League\Uri\UriScheme::Redis.
	SchemeRedis UriScheme = "redis"
	// SchemeRsync denotes rsync. PHP equivalent: League\Uri\UriScheme::Rsync.
	SchemeRsync UriScheme = "rsync"
	// SchemeRTSP denotes rtsp. PHP equivalent: League\Uri\UriScheme::Rtsp.
	SchemeRTSP UriScheme = "rtsp"
	// SchemeRTSPS denotes rtsps. PHP equivalent: League\Uri\UriScheme::Rtsps.
	SchemeRTSPS UriScheme = "rtsps"
	// SchemeRTSPU denotes rtspu. PHP equivalent: League\Uri\UriScheme::Rtspu.
	SchemeRTSPU UriScheme = "rtspu"
	// SchemeSFTP denotes sftp. PHP equivalent: League\Uri\UriScheme::Sftp.
	SchemeSFTP UriScheme = "sftp"
	// SchemeWSS denotes wss. PHP equivalent: League\Uri\UriScheme::Wss.
	SchemeWSS UriScheme = "wss"
	// SchemeWS denotes ws. PHP equivalent: League\Uri\UriScheme::Ws.
	SchemeWS UriScheme = "ws"
	// SchemeSIP denotes sip. PHP equivalent: League\Uri\UriScheme::Sip.
	SchemeSIP UriScheme = "sip"
	// SchemeSIPS denotes sips. PHP equivalent: League\Uri\UriScheme::Sips.
	SchemeSIPS UriScheme = "sips"
	// SchemeSMB denotes smb. PHP equivalent: League\Uri\UriScheme::Smb.
	SchemeSMB UriScheme = "smb"
	// SchemeSMTP denotes smtp. PHP equivalent: League\Uri\UriScheme::Smtp.
	SchemeSMTP UriScheme = "smtp"
	// SchemeSNMP denotes snmp. PHP equivalent: League\Uri\UriScheme::Snmp.
	SchemeSNMP UriScheme = "snmp"
	// SchemeSSH denotes ssh. PHP equivalent: League\Uri\UriScheme::Ssh.
	SchemeSSH UriScheme = "ssh"
	// SchemeSteam denotes steam. PHP equivalent: League\Uri\UriScheme::Steam.
	SchemeSteam UriScheme = "steam"
	// SchemeSVN denotes svn. PHP equivalent: League\Uri\UriScheme::Svn.
	SchemeSVN UriScheme = "svn"
	// SchemeTel denotes tel. PHP equivalent: League\Uri\UriScheme::Tel.
	SchemeTel UriScheme = "tel"
	// SchemeTelnet denotes telnet. PHP equivalent: League\Uri\UriScheme::Telnet.
	SchemeTelnet UriScheme = "telnet"
	// SchemeTn3270 denotes tn3270. PHP equivalent: League\Uri\UriScheme::Tn3270.
	SchemeTn3270 UriScheme = "tn3270"
	// SchemeURN denotes urn. PHP equivalent: League\Uri\UriScheme::Urn.
	SchemeURN UriScheme = "urn"
	// SchemeVentrilo denotes ventrilo. PHP equivalent: League\Uri\UriScheme::Ventrilo.
	SchemeVentrilo UriScheme = "ventrilo"
	// SchemeVNC denotes vnc. PHP equivalent: League\Uri\UriScheme::Vnc.
	SchemeVNC UriScheme = "vnc"
	// SchemeWAIS denotes wais. PHP equivalent: League\Uri\UriScheme::Wais.
	SchemeWAIS UriScheme = "wais"
	// SchemeXMPP denotes xmpp. PHP equivalent: League\Uri\UriScheme::Xmpp.
	SchemeXMPP UriScheme = "xmpp"
)

var allSchemes = [...]UriScheme{SchemeAbout, SchemeAcap, SchemeBitcoin, SchemeGeo, SchemeBlob, SchemeAFP, SchemeData, SchemeDict, SchemeDNS, SchemeFile, SchemeFTP, SchemeGit, SchemeGopher, SchemeHTTP, SchemeHTTPS, SchemeIMAP, SchemeIMAPS, SchemeIPP, SchemeIPPS, SchemeIRC, SchemeIRCS, SchemeJavascript, SchemeLDAP, SchemeLDAPS, SchemeMagnet, SchemeMailto, SchemeMMS, SchemeMSRP, SchemeMSRPS, SchemeMTQP, SchemeNews, SchemeNFS, SchemeNNTP, SchemeNNTPS, SchemePKCS11, SchemePOP, SchemeProspero, SchemeRedis, SchemeRsync, SchemeRTSP, SchemeRTSPS, SchemeRTSPU, SchemeSFTP, SchemeWSS, SchemeWS, SchemeSIP, SchemeSIPS, SchemeSMB, SchemeSMTP, SchemeSNMP, SchemeSSH, SchemeSteam, SchemeSVN, SchemeTel, SchemeTelnet, SchemeTn3270, SchemeURN, SchemeVentrilo, SchemeVNC, SchemeWAIS, SchemeXMPP}
var schemePorts = map[UriScheme]int{
	SchemeAcap:     674,
	SchemeAFP:      548,
	SchemeDict:     2628,
	SchemeDNS:      53,
	SchemeFTP:      21,
	SchemeHTTP:     80,
	SchemeWS:       80,
	SchemeHTTPS:    443,
	SchemeWSS:      443,
	SchemeGit:      9418,
	SchemeGopher:   70,
	SchemeIMAP:     143,
	SchemeIMAPS:    993,
	SchemeIPP:      631,
	SchemeIPPS:     631,
	SchemeIRC:      194,
	SchemeIRCS:     6697,
	SchemeLDAP:     389,
	SchemeLDAPS:    636,
	SchemeMMS:      1755,
	SchemeMSRP:     2855,
	SchemeMSRPS:    2855,
	SchemeMTQP:     1038,
	SchemeNFS:      111,
	SchemeNNTP:     119,
	SchemeNNTPS:    563,
	SchemePOP:      110,
	SchemeProspero: 1525,
	SchemeRedis:    6379,
	SchemeRsync:    873,
	SchemeRTSP:     554,
	SchemeRTSPS:    322,
	SchemeRTSPU:    5005,
	SchemeSFTP:     22,
	SchemeSSH:      22,
	SchemeSMB:      445,
	SchemeSMTP:     25,
	SchemeSNMP:     161,
	SchemeSVN:      3690,
	SchemeTelnet:   23,
	SchemeTn3270:   23,
	SchemeVentrilo: 3784,
	SchemeVNC:      5900,
	SchemeWAIS:     210,
	SchemeXMPP:     80,
}

// DefaultPort returns the registered port when defined. PHP equivalent: League\Uri\UriScheme::port.
func (s UriScheme) DefaultPort() *int {
	p, ok := schemePorts[UriScheme(strings.ToLower(string(s)))]
	if !ok {
		return nil
	}
	return IntPtr(p)
}

// Type identifies the scheme's structure. PHP equivalent: League\Uri\UriScheme::type.
func (s UriScheme) Type() SchemeType {
	switch UriScheme(strings.ToLower(string(s))) {
	case SchemeURN, SchemeAbout, SchemeBitcoin, SchemeBlob, SchemeData, SchemeGeo, SchemeJavascript, SchemeMagnet, SchemeMailto, SchemePKCS11, SchemeSIP, SchemeSIPS, SchemeTel:
		return SchemeOpaque
	case SchemeFile:
		return SchemeHierarchical
	}
	if s.DefaultPort() != nil {
		return SchemeHierarchical
	}
	return SchemeUnknown
}

// IsOpaque reports opaque scheme structure. PHP equivalent: League\Uri\SchemeType::isOpaque.
func (s SchemeType) IsOpaque() bool { return s == SchemeOpaque }

// IsHierarchical reports hierarchical scheme structure. PHP equivalent: League\Uri\SchemeType::isHierarchical.
func (s SchemeType) IsHierarchical() bool { return s == SchemeHierarchical }

// IsUnknown reports unknown scheme structure. PHP equivalent: League\Uri\SchemeType::isUnknown.
func (s SchemeType) IsUnknown() bool { return s == SchemeUnknown }

// IsWhatWGSpecial identifies schemes with tuple origins. PHP equivalent: League\Uri\UriScheme::isWhatWgSpecial.
func (s UriScheme) IsWhatWGSpecial() bool {
	switch UriScheme(strings.ToLower(string(s))) {
	case SchemeFTP, SchemeHTTP, SchemeHTTPS, SchemeWS, SchemeWSS:
		return true
	default:
		return false
	}
}

// SchemesForPort returns schemes in enumeration order. PHP equivalent: League\Uri\UriScheme::fromPort.
func SchemesForPort(port int) []UriScheme {
	var out []UriScheme
	for _, s := range allSchemes {
		if p, ok := schemePorts[s]; ok && p == port {
			out = append(out, s)
		}
	}
	return out
}

// Builder starts a builder with this scheme. PHP equivalent: League\Uri\UriScheme::builder.
func (s UriScheme) Builder() *Builder { return NewBuilder().Scheme(StrPtr(string(s))) }

// Port returns the scheme's default port. PHP equivalent: League\Uri\UriScheme::port.
func (s UriScheme) Port() *int { return s.DefaultPort() }
