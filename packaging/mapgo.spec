Name:           mapgo
Version:        26.1.1
Release:        %autorelease
Summary:        A lightweight TCP port scanner written in Go.

License:        MIT
URL:            https://github.com/xNythal/mapgo
Source0:        {{{ git_repo_pack }}}

BuildRequires:  golang
BuildRequires:  rpmautospec

%global debug_package %{nil}

%description
Mapgo scans a target for open TCP ports, identifies services using a bundled port-to-service database, and can export results as plain text, Markdown, or JSON.

%prep
{{{ git_repo_setup_macro }}}

%build
go build -mod=vendor -trimpath -ldflags="-s -w" -o mapgo .

%install
install -Dpm0755 mapgo %{buildroot}%{_bindir}/mapgo

%files
%{_bindir}/mapgo
%license LICENSE
%doc README.md

%changelog
%autochangelog